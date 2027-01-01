package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FanSoftLab/mdman/locales"
)

type app struct {
	win *mygo.Window // nil in tests
	ctx *ui.Context

	docs     *ui.Signal[[]*doc] // never empty
	current  *ui.Signal[*doc]
	settings *settings
	recents  *recents
	remote   *remoteImages
	sidebar  *sidebar

	help     *ui.Signal[bool]
	starting bool // the tabs of the last session open
	helpPage *ui.Signal[int]
	table    *ui.Signal[*tableEditor] // nil while no table is edited
	find     finder
	showTop  *ui.Signal[bool] // the bars, while they hide automatically
	showSide *ui.Signal[bool]
	unsaveds func() // cancels the save of the settings that waits
	closing  bool   // the user has agreed to close
}

// newApp makes the app with one new document. It keeps its settings in the folder
// dir, unless that is empty.
func newApp(dir string) *app {
	in := func(name string) string {
		if dir == "" {
			return ""
		}

		return filepath.Join(dir, name)
	}
	a := &app{
		settings: newSettings(in("settings.json")),
		recents:  newRecents(in("recent.json")),
		remote:   newRemoteImages(isPublic),
		help:     ui.NewSignal(false),
		helpPage: ui.NewSignal(0),
		table:    ui.NewSignal[*tableEditor](nil),
		find:     newFinder(),
		showTop:  ui.NewSignal(false),
		showSide: ui.NewSignal(false),
	}
	a.sidebar = newSidebar(a)
	d := a.newDoc()
	a.docs = ui.NewSignalFunc([]*doc{d}, slices.Equal)
	a.current = ui.NewSignal(d)

	return a
}

// doc returns the document in front.
func (a *app) doc() *doc { return a.current.Peek() }

var (
	page   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	grow   = s.Of(s.Grow(1), s.MinWidth(0))
	status = s.Of(s.Gap(16), s.Padding(4, 12), s.Background(s.Palette.Surface), s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	small = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	edge  = s.Of(s.Width(s.Fill), s.Height(6), s.Background(s.Palette.Surface))
	side  = s.Of(s.Width(6), s.Height(s.Fill), s.Background(s.Palette.Surface))
)

func (a *app) view() {
	c := ui.Current()
	a.ctx = c
	c.SetThemes(lightTheme, darkTheme)

	ui.Watch(a.settings.look, func(o, was options) {
		if was == (options{}) {
			return // the first run
		}
		for _, d := range a.docs.Peek() {
			d.editor.SoftWrap = o.Wrap
			d.editor.Refresh()
			if o.Math != was.Math || o.Mermaid != was.Mermaid || o.RemoteImages != was.RemoteImages {
				d.configure()
				if isMarkdown(d.path.Peek()) {
					d.preview.update(c, d.editor.Buffer.Snapshot())
				}
			}
		}
	})
	type shown struct {
		doc  *doc
		mode int
		toc  bool
	}
	ui.Watch(func() shown {
		return shown{a.current.Get(), a.settings.mode.Get(), a.settings.panel.Get() == panelTOC}
	}, func(now, _ shown) { now.doc.catchUp() })
	ui.Watch(a.state, func(_, was string) {
		if was != "" {
			a.saveSoon()
		}
	})
	ui.Watch(func() string { return a.current.Get().title() }, func(title, _ string) {
		if a.win != nil {
			a.win.SetTitle(title + " — mdman")
		}
	})
	ui.Watch(a.settings.themeApp.Get, func(theme, _ string) {
		if a.win != nil {
			mygo.Theme.SetSource(mygo.ThemeSource(theme))
		}
	})
	ui.Watch(a.settings.locale.Get, func(tag, was string) {
		if a.win != nil && (tag != "" || was != "") {
			mygo.App.SetLocale(tag)
		}
	})
	a.shortcuts()
	a.watchFile()

	ui.Column().Style(page).Children(func() {
		hidden := func() bool { return a.settings.autoHide.Get() && !a.showTop.Get() }
		ui.Show(hidden, func() {
			ui.Box().Style(edge).OnHover(func(in bool) { a.showTop.Set(a.showTop.Peek() || in) })
		})
		ui.Column().Style(s.Width(s.Fill)).Hidden(hidden).OnHover(a.leave(a.showTop)).Children(func() {
			a.topBar()
			ui.Show(a.editing, a.toolbar)
		})
		ui.Row().Style(body, s.Align(s.Stretch)).Children(func() {
			ui.Show(func() bool { return a.settings.autoHide.Get() && !a.showSide.Get() }, func() {
				ui.Box().Style(side).OnHover(func(in bool) { a.showSide.Set(a.showSide.Peek() || in) })
			})
			ui.Split(a.settings.sidebarWidth, a.sidebar.view, func() {
				ui.Column().Style(page).Children(func() {
					a.find.bar(a)
					ui.Dynamic(func() { a.current.Get().view(a.settings.mode.Get()) })
				})
			}).Collapsed(func() bool {
				if a.settings.autoHide.Get() {
					return !a.showSide.Get()
				}

				return a.crowded() || !a.settings.sidebar.Get()
			}).Limits(ui.SplitLimits{FirstMin: 150, FirstMax: 500, SecondMin: 300}).
				Reset(sidebarWidth).Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
			a.panels()
		})
		a.statusBar()
	})
	a.helpDialog()
	a.tableDialog()
}

// crowded reports whether the window has no room for the sidebar, a panel and the
// text at once. The panel, which the user opened last, then stays.
func (a *app) crowded() bool {
	return a.settings.panel.Get() != panelNone && a.ctx.Size().Get().Width < 1100
}

func (a *app) toggleSidebar() {
	if ui.Untrack(a.crowded) {
		a.settings.panel.Set(panelNone)
		a.settings.sidebar.Set(true)

		return
	}
	a.settings.sidebar.Set(!a.settings.sidebar.Peek())
}

// leave hides an automatic bar once the pointer is off it, unless a menu of it is
// open.
func (a *app) leave(shown *ui.Signal[bool]) func(bool) {
	return func(in bool) {
		if !in && !a.ctx.PopoverMenuOpen() {
			shown.Set(false)
		}
	}
}

func (a *app) shortcuts() {
	for _, k := range []struct {
		mods ui.Modifiers
		key  ui.Key
		run  func()
	}{
		{ui.Cmd, ui.KeyO, a.open},
		{ui.Cmd, ui.KeyN, a.newFile},
		{ui.Cmd, ui.KeyT, a.newFile},
		{ui.Cmd, ui.KeyW, func() { a.close(a.doc()) }},
		{ui.Cmd, ui.KeyS, func() { a.save(a.doc(), false, nil) }},
		{ui.Cmd | ui.Shift, ui.KeyS, func() { a.save(a.doc(), true, nil) }},
		{ui.Cmd, ui.KeyP, a.print},
		{ui.Cmd, ui.KeyF, func() { a.search(editor.Find) }},
		{ui.Cmd, ui.KeyH, func() { a.search(editor.FindReplace) }},
		{ui.Ctrl, ui.KeyTab, func() { a.turn(1) }},
		{ui.Ctrl | ui.Shift, ui.KeyTab, func() { a.turn(-1) }},
		{0, ui.KeyF1, func() { a.openHelp(helpOverview) }},
		{ui.Shift, ui.KeyF1, func() { a.openHelp(helpShortcuts) }},
		{0, ui.KeyEscape, func() { a.settings.panel.Set(panelNone) }},
	} {
		ui.Shortcut(k.mods, k.key, k.run)
	}
}

func (a *app) statusBar() {
	ui.Row().Style(status).Children(func() {
		ui.Text(func() string {
			pos := a.current.Get().editor.CursorPos()
			return locales.StatusPosition(pos.Line+1, pos.Col+1)
		}).Style(small)
		ui.Text(func() string {
			return locales.StatusLines(a.current.Get().lines.Get())
		}).Style(small)
		ui.Spacer()
		ui.Text(func() string { return shortPath(a.current.Get().path.Get()) }).
			Style(small, s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
	})
}

// resetLayout puts the panels where they were at first.
func (a *app) resetLayout() {
	st := a.settings
	st.sidebar.Set(true)
	st.sidebarWidth.Set(sidebarWidth)
	st.split.Set(editorShare)
	st.panelW.Set(panelWidth)
	st.panel.Set(panelNone)
	st.autoHide.Set(false)
	st.mode.Set(modeBoth)
}

// state is all that the settings file keeps, for noticing that it changed.
func (a *app) state() string {
	values := a.settings.values()
	values["session"] = a.session()
	data, err := json.Marshal(values)
	if err != nil {
		return ""
	}

	return string(data)
}

func (a *app) session() (now session) {
	now.Tabs = []sessionTab{} // not null: earlier builds read the file too
	for i, d := range a.docs.Get() {
		path := d.path.Get()
		if path == "" {
			continue
		}
		id := strconv.Itoa(i + 1)
		now.Tabs = append(now.Tabs, sessionTab{ID: id, Title: filepath.Base(path), Path: path})
		if d == a.current.Get() {
			now.Active = id
		}
	}

	return now
}

// saveSoon saves the settings once they have rested for a moment: a divider being
// dragged changes them all the time.
func (a *app) saveSoon() {
	if a.unsaveds != nil {
		a.unsaveds()
	}
	a.unsaveds = a.ctx.After(500*time.Millisecond, a.saveSettings)
}

func (a *app) saveSettings() {
	if a.unsaveds != nil {
		a.unsaveds()
		a.unsaveds = nil
	}
	a.settings.session = ui.Untrack(a.session)
	if err := a.settings.save(); err != nil {
		a.fail(locales.FailSettings(), err)
	}
}

// start opens the tabs of the last session and then the files the user named.
func (a *app) start(files []string) {
	// Only the document that stays in front is parsed.
	a.starting = true
	defer func() {
		a.starting = false
		a.doc().catchUp()
	}()
	last := a.settings.session
	var front *doc
	for _, tab := range last.Tabs {
		if _, err := os.Stat(tab.Path); err != nil {
			continue // moved or deleted since
		}
		if d := a.load(tab.Path, ""); d != nil && tab.ID == last.Active {
			front = d
		}
	}
	if front != nil {
		a.current.Set(front)
	}
	a.loadAll(files)
}

// add puts a new document after the one in front, and brings it there. A new
// document nobody used gives its place.
func (a *app) add() *doc {
	if d := a.doc(); d.unused() {
		return d
	}
	d := a.newDoc()
	docs := slices.Clone(a.docs.Peek())
	a.docs.Set(slices.Insert(docs, slices.Index(docs, a.doc())+1, d))
	a.current.Set(d)

	return d
}

// turn brings the tab by places further to the front.
func (a *app) turn(by int) {
	docs := a.docs.Peek()
	a.current.Set(docs[(slices.Index(docs, a.doc())+by+len(docs))%len(docs)])
}

func (a *app) close(d *doc) {
	a.unlessUnsaved(d, func() { a.remove(d) })
}

func (a *app) remove(d *doc) {
	docs := slices.Clone(a.docs.Peek())
	i := slices.Index(docs, d)
	if i < 0 {
		return
	}
	d.off()
	docs = slices.Delete(docs, i, i+1)
	if len(docs) == 0 {
		docs = append(docs, a.newDoc())
	}
	if a.doc() == d {
		a.current.Set(docs[min(i, len(docs)-1)])
	}
	a.docs.Set(docs)
}

// unsaved reports whether any document has changes to lose.
func (a *app) unsaved() bool {
	return slices.ContainsFunc(a.docs.Peek(), func(d *doc) bool { return d.editor.Buffer.Modified() })
}

// closeAll runs then once no document has changes to lose: it asks about them one
// after another. The tabs stay, for the next session.
func (a *app) closeAll(then func()) { a.closeNext(a.docs.Peek(), then) }

func (a *app) closeNext(docs []*doc, then func()) {
	for i, d := range docs {
		if d.editor.Buffer.Modified() {
			a.unlessUnsaved(d, func() { a.closeNext(docs[i+1:], then) })
			return
		}
	}
	then()
}

func filters() []mygo.FileFilter {
	return []mygo.FileFilter{
		{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown", "txt"}},
		{Name: locales.AllFiles(), Extensions: []string{"*"}},
	}
}

func (a *app) newFile() { a.add() }

func (a *app) open() {
	dir := a.settings.workspace.Peek()
	if p := a.doc().path.Peek(); p != "" {
		dir = filepath.Dir(p)
	}
	opts := mygo.OpenDialogOptions{Parent: a.win, Title: locales.OpenFile(), DefaultPath: dir, Filters: filters(), Multiple: true}
	go func() {
		paths, err := mygo.Dialog.Open(opts)
		a.ctx.Post(func() {
			if err != nil {
				a.fail(locales.FailOpen(""), err)
			}
			a.loadAll(paths)
		})
	}()
}

func (a *app) loadAll(paths []string) {
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			a.sidebar.openFolder(path)
			continue
		}
		a.load(path, "")
	}
}

// load opens a file in a tab, or brings its tab to the front, and goes to the
// heading anchor if there is one. It returns nil when there is no such document.
func (a *app) load(path, anchor string) *doc {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	d := a.opened(path)
	if d != nil {
		a.current.Set(d)
		d.goTo(anchor)
	} else {
		text, mtime, err := readText(path)
		if err != nil {
			a.fail(locales.FailOpen(filepath.Base(path)), err)
			return nil
		}
		d = a.add()
		d.show(path, text, mtime, anchor)
	}
	a.remember(path)

	return d
}

// remember puts path first among the recent files.
func (a *app) remember(path string) {
	if err := a.recents.add(path, int(a.settings.recentMax.Peek())); err != nil {
		a.fail(locales.FailSettings(), err)
	}
}

// opened returns the document of the file at path, whatever link leads to it.
func (a *app) opened(path string) *doc {
	path = realPath(path)
	for _, d := range a.docs.Peek() {
		if p := d.path.Peek(); p != "" && realPath(p) == path {
			return d
		}
	}

	return nil
}

func realPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}

	return path
}

// follow opens the file a link in d leads to.
func (a *app) follow(d *doc, link string) {
	path, anchor, ok := localLink(link)
	if !ok {
		return
	}
	file, err := findLinked(d.dir(), path)
	if err != nil {
		a.fail(locales.FailOpen(path), err)
		return
	}
	a.load(file, anchor)
}

// save writes the document, asking for a name when it has none or as is set, and
// runs then once it is saved.
func (a *app) save(d *doc, as bool, then func()) {
	path, known := d.path.Peek(), d.mtime
	if path != "" && !as {
		a.write(d, path, known, then)
		return
	}

	suggested := path
	if suggested == "" {
		suggested = filepath.Join(a.settings.workspace.Peek(), locales.UntitledFile())
	}
	opts := mygo.SaveDialogOptions{Parent: a.win, Title: locales.SaveAs(), DefaultPath: suggested, Filters: filters()}
	go func() {
		// The dialog itself asks before it replaces another file.
		to, err := mygo.Dialog.Save(opts)
		a.ctx.Post(func() {
			switch {
			case err != nil:
				a.fail(locales.FailSave(), err)
			case to != "":
				a.saveAs(d, to, then)
			}
		})
	}()
}

// saveAs writes the document to the path chosen in the dialog.
func (a *app) saveAs(d *doc, to string, then func()) {
	write := func() { a.write(d, to, time.Time{}, then) }
	to, added := withExtension(to)
	if _, err := os.Stat(to); added && err == nil && to != d.path.Peek() {
		a.ask(locales.AskReplace(filepath.Base(to)), []string{locales.Overwrite(), locales.Cancel()}, func(button int) {
			if button == 0 {
				write()
			}
		})

		return
	}
	write()
}

func (a *app) write(d *doc, path string, known time.Time, then func()) {
	if other := a.opened(path); other != nil && other != d {
		a.fail(locales.FailSave(), errOpenElsewhere)
		return
	}

	var data bytes.Buffer
	text := d.editor.Buffer.Snapshot()
	if _, err := d.editor.Buffer.WriteTo(&data); err != nil {
		a.fail(locales.FailSave(), err)
		return
	}

	mtime, err := writeFile(path, data.Bytes(), known, 0o644)
	if errors.Is(err, errChanged) {
		a.ask(locales.AskOverwrite(filepath.Base(path)), []string{locales.Overwrite(), locales.Cancel()}, func(button int) {
			if button == 0 {
				a.write(d, path, time.Time{}, then)
			}
		})

		return
	}
	if err != nil {
		a.fail(locales.FailSave(), err)
		return
	}

	d.mtime = mtime
	d.editor.Buffer.MarkSavedAt(text)
	d.editor.Refresh()
	if d.path.Peek() != path {
		d.path.Set(path)
		d.configure()
		if isMarkdown(path) {
			d.preview.update(a.ctx, text)
		} else {
			d.editor.Buffer.SetLanguage(editor.LanguageFor(path))
		}
		a.remember(path)
		a.sidebar.refresh()
	}
	if then != nil {
		then()
	}
}

var errOpenElsewhere = &said{locales.ErrOpenElsewhere}

// unlessUnsaved runs then at once, or after the user has decided what to do with
// the changes in d, which comes to the front.
func (a *app) unlessUnsaved(d *doc, then func()) {
	if !d.editor.Buffer.Modified() {
		then()
		return
	}
	a.current.Set(d)
	a.ask(locales.AskSave(d.name()), []string{locales.Save(), locales.DontSave(), locales.Cancel()}, func(button int) {
		switch button {
		case 0:
			a.save(d, false, then)
		case 1:
			then()
		}
	})
}

// ask shows a question whose last button cancels.
func (a *app) ask(message string, buttons []string, answer func(button int)) {
	opts := mygo.MessageOptions{Parent: a.win, Type: mygo.MessageWarning, Title: "mdman", Message: message, Buttons: buttons, CancelButton: len(buttons) - 1}
	go func() {
		r, err := mygo.Dialog.Message(opts)
		if err != nil {
			return // the same as Cancel
		}
		a.ctx.Post(func() { answer(r.Button) })
	}()
}

func (a *app) fail(what string, err error) {
	a.ctx.Toast(what + ": " + shortError(err))
}

// watchFile loads the document in front again when another program changes its
// file, unless it has changes of the user's: those are asked about at the save.
func (a *app) watchFile() {
	a.ctx.After(1500*time.Millisecond, func() {
		d := a.doc()
		path, known := d.path.Peek(), d.mtime
		if path == "" || d.editor.Buffer.Modified() {
			a.watchFile()
			return
		}
		// On a goroutine: a network folder may take long to answer.
		go func() {
			info, err := os.Stat(path)
			var text string
			var mtime time.Time
			changed := err == nil && !info.ModTime().Equal(known)
			if changed {
				text, mtime, err = readText(path)
			}
			a.ctx.Post(func() {
				if changed && err == nil && d.path.Peek() == path && d.mtime.Equal(known) && !d.editor.Buffer.Modified() {
					d.reload(text, mtime)
				}
				a.watchFile()
			})
		}()
	})
}
