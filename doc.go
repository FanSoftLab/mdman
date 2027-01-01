package main

import (
	"path/filepath"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FanSoftLab/mdman/locales"
)

// pane says which side the user scrolls; the other one follows it.
type pane int

const (
	paneEditor pane = iota
	panePreview
)

// doc is a document open in a tab.
type doc struct {
	app     *app
	editor  *editor.State
	preview *preview

	path   *ui.Signal[string]
	lines  *ui.Signal[int] // the editor tells of them only while it shows
	mtime  time.Time       // of the file as read or saved
	leader pane
	off    func()     // stops following the edits
	pane   ui.Element // the editor as it shows
}

func (a *app) newDoc() *doc {
	d := &doc{app: a, preview: newPreview(a.remote), path: ui.NewSignal(""), lines: ui.NewSignal(1)}

	buf := editor.NewBuffer("")
	buf.SetLanguage(editor.LanguageNamed("Markdown"))
	d.editor = &editor.State{
		Buffer: buf, SoftWrap: a.settings.wrap.Peek(), Label: locales.DocumentText(),
		NoScrollPastEnd: true, NoStickyScroll: true, LineHeight: 1.6, Font: editorFont, Bindings: bindings,
	}
	d.editor.OnInput = func(ev editor.InputEvent) bool {
		d.leader = paneEditor
		t, ok := toolFor(ev)
		if ok {
			t.run(d.editor)
		}

		return ok
	}
	d.editor.ContextMenu = a.editorMenu
	d.editor.OnCompletion = d.complete
	d.off = buf.OnEdit(func(_, text editor.Snapshot, _ []editor.Change) {
		d.lines.Set(text.LineCount())
		if isMarkdown(d.path.Peek()) {
			d.preview.update(a.ctx, text)
		}
	})
	d.preview.needed = d.parsed
	d.preview.applied = func() {
		if d.leader == paneEditor {
			d.followEditor()
		}
	}
	d.preview.openFile = func(link string) { a.follow(d, link) }
	d.configure()

	return d
}

// parsed reports whether the preview or the table of contents shows d.
func (d *doc) parsed() bool {
	a := d.app

	return !a.starting && a.doc() == d && (a.settings.mode.Peek() != modeEditor || a.settings.panel.Peek() == panelTOC)
}

// catchUp parses what was written while nothing showed it.
func (d *doc) catchUp() {
	if d.preview.late && isMarkdown(d.path.Peek()) {
		d.preview.update(d.app.ctx, d.editor.Buffer.Snapshot())
	}
}

// show replaces the document, and goes to the heading anchor if there is one.
func (d *doc) show(path, text string, mtime time.Time, anchor string) {
	d.mtime = mtime
	d.path.Set(path)
	if isMarkdown(path) {
		d.editor.Buffer.SetLanguage(editor.LanguageNamed("Markdown"))
	} else {
		d.editor.Buffer.SetLanguage(editor.LanguageFor(path))
	}
	d.editor.Buffer.Reset(text)
	d.editor.Buffer.MarkSaved()
	d.editor.Select(0, 0)
	d.editor.SetScrollY(0)
	d.lines.Set(d.editor.Buffer.LineCount())
	d.leader = paneEditor
	d.configure()
	if isMarkdown(path) {
		d.preview.open(d.app.ctx, d.editor.Buffer.Snapshot())
		d.goTo(anchor)
	}
}

// goTo scrolls to a heading, now or as soon as the document is parsed.
func (d *doc) goTo(anchor string) {
	if anchor != "" {
		d.leader = panePreview
		d.preview.goTo(d.app.ctx, anchor)
	}
}

// configure gives the preview the settings and the folder of the document.
func (d *doc) configure() {
	d.preview.configure(d.dir(), ui.Untrack(d.app.settings.look))
}

// dir is the folder of the document, or empty while it has none.
func (d *doc) dir() string {
	if p := d.path.Peek(); p != "" {
		return filepath.Dir(p)
	}

	return ""
}

// reload takes the text another program wrote, and stays where it is.
func (d *doc) reload(text string, mtime time.Time) {
	line, y := d.editor.CursorPos().Line, d.editor.ScrollY()
	d.editor.Buffer.Set(text)
	d.editor.Buffer.MarkSaved()
	d.mtime = mtime
	now := d.editor.Buffer.Snapshot()
	at := now.LineStart(min(line, now.LineCount()-1))
	d.editor.Select(at, at)
	d.editor.SetScrollY(y)
	d.app.ctx.Toast(locales.Reloaded(d.name()))
}

// focus gives the editor the keyboard.
func (d *doc) focus() {
	if d.pane.Valid() {
		d.pane.Focus()
	}
}

// heading returns the slug of the heading that what shows is under.
func (d *doc) heading() string {
	toc := d.preview.toc.Get()
	line := 0
	if d.app.editing() {
		y := d.editor.ScrollY()
		line = sort.Search(d.editor.Buffer.LineCount(), func(i int) bool { return d.editor.LineTop(i) > y+4 })
	} else {
		d.preview.scroll.Y()
		if i, _, ok := d.preview.top(); ok {
			from, to := d.preview.lines(i, d.editor.Buffer.LineCount())
			line = from + 1
			if len(toc) > 0 && to-from > 1 {
				_, part, _ := d.preview.top()
				line = from + 1 + int(part*float32(to-from))
			}
		}
	}
	slug := ""
	for _, h := range toc {
		if h.line >= max(line, 1) && slug != "" {
			break
		}
		slug = h.slug
	}

	return slug
}

// goToHeading brings a heading to the top of what shows.
func (d *doc) goToHeading(h heading) {
	if !ui.Untrack(d.app.editing) {
		d.goTo(h.slug)
		return
	}
	d.leader = paneEditor
	at := d.editor.Buffer.Snapshot().LineStart(min(h.line, d.editor.Buffer.LineCount()-1))
	d.editor.Select(at, at)
	d.editor.SetScrollY(d.editor.LineTop(h.line))
	d.followEditor()
}

func (d *doc) name() string {
	if p := d.path.Get(); p != "" {
		return filepath.Base(p)
	}

	return locales.Untitled()
}

func (d *doc) title() string {
	d.editor.Version()
	if d.editor.Buffer.Modified() {
		return d.name() + " •"
	}

	return d.name()
}

// unused reports whether d is a new document nothing was done with.
func (d *doc) unused() bool {
	return d.path.Peek() == "" && !d.editor.Buffer.Modified() && d.editor.Buffer.Snapshot().Len() == 0
}

// fresh is unused for the view, which follows it.
func (d *doc) fresh() bool {
	d.editor.Version()

	return d.path.Get() == "" && d.unused()
}

// view shows the document in the panes of mode.
func (d *doc) view(mode int) {
	split := d.app.settings.split
	ui.Watch(d.editor.ScrollY, func(_, _ float64) {
		if d.leader == paneEditor {
			d.followEditor()
		}
	})
	ui.Watch(d.preview.scroll.Y, func(_, _ float32) {
		if d.leader == panePreview {
			d.followPreview()
		}
	})

	switch {
	case mode == modeEditor || !isMarkdown(d.path.Get()):
		d.editorPane()
	case mode == modePreview:
		d.previewPane()
	default:
		ui.SplitPercent(split, d.editorPane, d.previewPane).Reset(editorShare).
			Limits(ui.SplitLimits{FirstMin: 120, SecondMin: 120}).Style(body)
	}
}

var (
	body = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	fill = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinHeight(0))
)

func (d *doc) editorPane() {
	ui.Column().Style(fill).OnHover(d.lead(paneEditor)).Children(func() {
		d.pane = editor.View(d.editor).Style(fill)
		d.pane.Focus()
	})
}

func (d *doc) previewPane() {
	ui.Column().Style(fill).OnHover(d.lead(panePreview)).OnScroll(func(ui.ScrollEvent) bool {
		d.leader = panePreview
		return false
	}).Children(func() {
		ui.Themed(d.app.previewTheme).Style(fill).Children(func() {
			ui.Show(d.fresh, d.app.startPage, d.preview.view)
		})
	})
}

func (d *doc) lead(p pane) func(bool) {
	return func(in bool) {
		if in {
			d.leader = p
		}
	}
}

// followEditor scrolls the preview to the block at the top of the editor.
func (d *doc) followEditor() {
	st, p := d.editor, d.preview
	if !d.app.settings.sync.Peek() || !p.shown() {
		return
	}

	lines := st.Buffer.LineCount()
	top := st.ScrollY()
	if end := st.LineTop(lines) - st.ViewportHeight(); end > 0 && top >= end-1 {
		p.list.ScrollToEnd()
		return
	}

	// By the height of the lines: VisibleLines still tells of the last frame.
	i := sort.Search(len(p.doc.starts), func(i int) bool {
		return st.LineTop(min(p.doc.starts[i], lines)) > top
	}) - 1
	if i < 0 {
		return
	}

	from, to := p.lines(i, lines)
	y0, y1 := st.LineTop(from), st.LineTop(to)
	part := 0.0
	if y1 > y0 {
		part = min(max((top-y0)/(y1-y0), 0), 1)
	}
	p.place(d.app.ctx, i, float32(part), 3)
}

// followPreview scrolls the editor to the block at the top of the preview.
func (d *doc) followPreview() {
	st, p := d.editor, d.preview
	i, part, ok := p.top()
	if !d.app.settings.sync.Peek() || !ok {
		return
	}

	lines := st.Buffer.LineCount()
	if p.scroll.MaxY() > 0 && p.scroll.Y() >= p.scroll.MaxY()-1 {
		st.SetScrollY(st.LineTop(lines))
		return
	}
	from, to := p.lines(i, lines)
	y0, y1 := st.LineTop(from), st.LineTop(to)
	st.SetScrollY(y0 + float64(part)*(y1-y0))
}
