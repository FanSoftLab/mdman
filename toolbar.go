package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FanSoftLab/mdman/locales"
)

var (
	topRow     = s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(6, 8), s.Align(s.Center), s.Background(s.Palette.Surface), lineBelow)
	toolbarRow = s.Of(s.Width(s.Fill), s.Gap(2), s.Padding(4, 8), s.Align(s.Center), s.Background(s.Palette.Background), lineBelow)
	lineBelow  = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	toolButton = s.Of(s.Width(30), s.Height(30), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	toolOn     = s.Checked(s.Background(s.Palette.Accent.Alpha(0.2)))
	toolIcon   = s.Of(s.Width(16), s.Height(16))
	toolText   = s.Of(s.FontSize(12), s.FontWeight(s.Bold))
	divider    = s.Of(s.Width(1), s.Height(18), s.Margin(0, 4), s.Background(s.Palette.Border), s.NoShrink(true))
)

// iconButton is a button that shows an icon, named by label.
func iconButton(icon *ui.SVG, label func() string) ui.Element {
	return ui.Button("").Style(toolButton, s.Background(s.Transparent), s.BorderColor(s.Transparent)).Label(label).Tooltip(label).
		Children(func() { ui.Icon(icon).Style(toolIcon) })
}

// tool is a command that changes the text.
type tool struct {
	label func() string
	icon  *ui.SVG // or text
	text  string
	mods  ui.Modifiers
	key   ui.Key // 0 when it has no shortcut
	run   func(st *editor.State)
	open  func(a *app) // for a tool with a window of its own, in place of run
}

func (t tool) name() string {
	if t.key == 0 {
		return t.label()
	}

	return t.label() + " (" + ui.ShortcutText(t.mods, t.key) + ")"
}

func marked(marker string) func(*editor.State) {
	return func(st *editor.State) { toggleInline(st, marker) }
}

func headingTool(level int, key ui.Key) tool {
	return tool{
		label: func() string { return locales.HeadingLevel(level) }, text: "H" + string(rune('0'+level)),
		mods: ui.Cmd | ui.Alt, key: key, run: func(st *editor.State) { toggleHeading(st, level) },
	}
}

var (
	textTools = []tool{
		{label: locales.Bold, icon: iconBold, mods: ui.Cmd, key: ui.KeyB, run: marked(markBold)},
		{label: locales.Italic, icon: iconItalic, mods: ui.Cmd, key: ui.KeyI, run: marked(markItalic)},
		{label: locales.Strikethrough, icon: iconStrike, mods: ui.Cmd | ui.Shift, key: ui.KeyBackquote, run: marked(markStrike)},
		{label: locales.InlineCode, icon: iconCode, mods: ui.Cmd, key: ui.KeyBackquote, run: toggleCode},
	}
	headingTools = []tool{
		headingTool(1, ui.Key1), headingTool(2, ui.Key2), headingTool(3, ui.Key3),
		headingTool(4, ui.Key4), headingTool(5, ui.Key5), headingTool(6, ui.Key6),
	}
	listTools = []tool{
		{label: locales.BulletList, icon: iconBullets, mods: ui.Cmd, key: ui.KeyPeriod, run: toggleBullets},
		{label: locales.NumberedList, icon: iconNumbers, mods: ui.Cmd | ui.Shift, key: ui.KeyPeriod, run: toggleNumbers},
		{label: locales.TaskList, icon: iconTasks, run: toggleTasks},
	}
	insertTools = []tool{
		{label: locales.Link, icon: iconLink, mods: ui.Cmd, key: ui.KeyK, run: insertLink},
		{label: locales.Image, icon: iconImage, run: insertImage},
		{label: locales.CodeBlock, icon: iconCodeBlock, run: func(st *editor.State) { wrapBlock(st, "```", "```") }},
		{label: locales.Table, icon: iconTable, open: (*app).openTable},
		{label: locales.Blockquote, icon: iconQuote, mods: ui.Cmd, key: ui.KeyQ, run: toggleQuote},
		{label: locales.HorizontalRule, icon: iconRule, run: snippetRule.insert},
	}
	mathTools = []tool{
		{label: locales.InlineMath, text: "∑", run: marked(markMath)},
		{label: locales.MathBlock, text: "∫", run: snippetMath.insert},
	}
	diagramTools = []tool{
		{label: locales.BasicDiagram, run: snippetDiagram.insert},
		{label: locales.Flowchart, run: snippetFlowchart.insert},
		{label: locales.SequenceDiagram, run: snippetSequence.insert},
		{label: locales.PieChart, run: snippetPie.insert},
	}
	// keyTools are those with shortcuts.
	keyTools = [][]tool{textTools, headingTools, listTools, insertTools}
)

// codes are where the keys of the tools are on the keyboard: with Shift, some
// layouts type no key that has a name there.
var codes = map[ui.Key]ui.KeyCode{
	ui.KeyBackquote: ui.CodeBackquote, ui.KeyPeriod: ui.CodePeriod,
	ui.Key1: ui.CodeDigit1, ui.Key2: ui.CodeDigit2, ui.Key3: ui.CodeDigit3,
	ui.Key4: ui.CodeDigit4, ui.Key5: ui.CodeDigit5, ui.Key6: ui.CodeDigit6,
}

// toolFor returns the tool of a key pressed in the editor.
func toolFor(ev editor.InputEvent) (tool, bool) {
	if ev.Kind != editor.InputKeyDown {
		return tool{}, false
	}
	for _, group := range keyTools {
		for _, t := range group {
			if t.key != 0 && ev.Mods == t.mods && (ev.Key == t.key || ev.Key == ui.KeyUnknown && ev.Code == codes[t.key]) {
				return t, true
			}
		}
	}

	return tool{}, false
}

// use runs a tool on the document in front, and gives the keyboard back to it.
func (a *app) use(t tool) {
	d := a.doc()
	if !a.editing() {
		return
	}
	d.leader = paneEditor
	if t.open != nil {
		t.open(a)
		return
	}
	t.run(d.editor)
	d.focus()
}

// editing reports whether the editor shows.
func (a *app) editing() bool {
	return a.settings.mode.Get() != modePreview || !isMarkdown(a.current.Get().path.Get())
}

// topBar has the tabs and what is about the whole window.
func (a *app) topBar() {
	ui.Row().Style(topRow).Children(func() {
		iconButton(iconMenu, locales.ToggleSidebar).OnClick(a.toggleSidebar)
		a.tabs()
		ui.Segmented(a.settings.mode, locales.ModeEditor(), locales.ModeSplit(), locales.ModePreview()).
			Label(locales.ViewMode()).Style(s.NoShrink(true))
		ui.Row().Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			iconButton(iconFind, locales.FindReplace).OnClick(func() { a.search(editor.FindReplace) })
			a.panelButton(panelTOC, iconTOC, locales.Toc)
			a.panelButton(panelRecent, iconRecent, locales.Recent)
			a.panelButton(panelSettings, iconSettings, locales.Settings)
			iconButton(iconHelp, locales.Help).OnClick(func() { a.openHelp(helpOverview) })
			iconButton(iconMore, locales.MoreOptions).PopoverMenuButton(a.moreMenu)
		})
	})
}

// toolbar has the tools for the text. It shows only while there is text to edit.
func (a *app) toolbar() {
	ui.Row().Style(toolbarRow).Children(func() {
		iconButton(iconSave, func() string { return locales.Save() + " (" + ui.ShortcutText(ui.Cmd, ui.KeyS) + ")" }).
			OnClick(func() { a.save(a.doc(), false, nil) })
		ui.Box().Style(divider)
		ui.Toolbar(func() {
			buttons := func(tools []tool) {
				for _, t := range tools {
					ui.Button("").Style(toolButton).Label(t.name).Tooltip(t.name).
						OnClick(func() { a.use(t) }).Children(func() {
						if t.icon != nil {
							ui.Icon(t.icon).Style(toolIcon)
						} else {
							ui.Text(t.text).Style(toolText)
						}
					})
				}
			}
			for i, group := range [][]tool{textTools, headingTools[:3], listTools, insertTools, mathTools} {
				if i > 0 {
					ui.Box().Style(divider)
				}
				buttons(group)
			}
			ui.Button("").Style(toolButton).Label(locales.InsertDiagram).Tooltip(locales.InsertDiagram).
				Children(func() { ui.Icon(iconDiagram).Style(toolIcon) }).
				PopoverMenuButton(func(m *ui.Menu) { a.toolItems(m, diagramTools) })
		}).Label(locales.Formatting).Style(grow, s.Background(s.Transparent), s.Padding(0))
	})
}

func (a *app) toolItems(m *ui.Menu, tools []tool) {
	for _, t := range tools {
		it := m.Item(t.label()).OnClick(func() { a.use(t) })
		if t.key != 0 {
			it.Shortcut(t.mods, t.key)
		}
	}
}

// moreMenu is the menu of the window.
func (a *app) moreMenu(m *ui.Menu) {
	m.Item(locales.OpenFile()).Shortcut(ui.Cmd, ui.KeyO).OnClick(a.open)
	m.Item(locales.OpenFolder()).OnClick(a.sidebar.choose)
	m.Item(locales.SaveAs()).Shortcut(ui.Cmd|ui.Shift, ui.KeyS).OnClick(func() { a.save(a.doc(), true, nil) })
	m.Item(locales.Print()).Shortcut(ui.Cmd, ui.KeyP).OnClick(a.print)
	m.Separator()
	for _, it := range []struct {
		label string
		on    *ui.Signal[bool]
	}{
		{locales.WordWrap(), a.settings.wrap}, {locales.SyncScroll(), a.settings.sync}, {locales.AutoHide(), a.settings.autoHide},
	} {
		m.Item(it.label).Checked(it.on.Get()).OnClick(func() { it.on.Set(!it.on.Peek()) })
	}
	m.Item(locales.ResetLayout()).OnClick(a.resetLayout)
}

// editorMenu adds the Markdown commands to the menu of the editor.
func (a *app) editorMenu(m *ui.Menu) {
	if a.hasTable() {
		m.Item(locales.EditTable()).OnClick(a.openTable)
		m.Separator()
	}
	a.toolItems(m, textTools)
	a.toolItems(m, listTools)
	m.Separator()
	m.Submenu(locales.Heading(), func(m *ui.Menu) { a.toolItems(m, headingTools) })
	m.Submenu(locales.CategoryInsert(), func(m *ui.Menu) {
		a.toolItems(m, insertTools)
		a.toolItems(m, mathTools)
	})
	m.Submenu(locales.InsertDiagram(), func(m *ui.Menu) { a.toolItems(m, diagramTools) })
	m.Separator()
	m.Item(locales.FindReplace()).Shortcut(ui.Cmd, ui.KeyH).OnClick(func() { a.search(editor.FindReplace) })
}
