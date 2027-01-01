package main

import (
	_ "embed"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/FanSoftLab/mdman/locales"
)

// Pages of the help.
const (
	helpOverview = iota
	helpShortcuts
	helpMarkdown
	helpAbout
	helpLicenses
)

// licenseTexts are the licenses of all that is inside the program, made by
// scripts/licenses.sh.
//
//go:embed third_party/licenses.txt
var licenseTexts string

//go:embed build/appicon.svg
var appIconSource []byte

var appIcon = ui.MustParseSVG(appIconSource)

// components are the main parts of mdman.
var components = []struct{ name, license, url string }{
	{"MyGo", "MIT", "https://github.com/egoist/mygo"},
	{"untie", "MIT OR Apache-2.0", "https://github.com/caelyreth/untie"},
	{"go-mermaid", "MIT", "https://github.com/zkrebbekx/go-mermaid"},
	{"STIX Two Math", "OFL-1.1", "https://github.com/stipub/stixfonts"},
	{"go-text/typesetting", "Unlicense OR BSD-3-Clause", "https://github.com/go-text/typesetting"},
	{"Go", "BSD-3-Clause", "https://go.dev"},
	{"Octicons", "MIT", "https://github.com/primer/octicons"},
	{"Material Icons", "Apache-2.0", "https://github.com/google/material-design-icons"},
	{"Feather", "MIT", "https://github.com/feathericons/feather"},
	{"Font Awesome Free", "CC BY 4.0", "https://github.com/FortAwesome/Font-Awesome"},
}

type shortcut struct {
	mods ui.Modifiers
	key  ui.Key
	name func() string
}

func (k shortcut) keys() string { return ui.ShortcutText(k.mods, k.key) }

// shortcutGroups are the keys the help tells of.
func shortcutGroups() []struct {
	name func() string
	keys []shortcut
} {
	of := func(groups ...[]tool) (keys []shortcut) {
		for _, group := range groups {
			for _, t := range group {
				if t.key != 0 {
					keys = append(keys, shortcut{t.mods, t.key, t.label})
				}
			}
		}

		return keys
	}

	return []struct {
		name func() string
		keys []shortcut
	}{
		{locales.GroupFile, []shortcut{
			{ui.Cmd, ui.KeyS, locales.Save}, {ui.Cmd | ui.Shift, ui.KeyS, locales.SaveAs}, {ui.Cmd, ui.KeyO, locales.OpenFile},
			{ui.Cmd, ui.KeyT, locales.NewTab}, {ui.Cmd, ui.KeyW, locales.CloseTab}, {ui.Ctrl, ui.KeyTab, locales.NextTab},
			{ui.Ctrl | ui.Shift, ui.KeyTab, locales.PreviousTab}, {ui.Cmd, ui.KeyP, locales.Print}, {0, ui.KeyF1, locales.Help},
			{ui.Shift, ui.KeyF1, locales.MarkdownShortcuts},
		}},
		{locales.GroupFormatting, of(textTools, insertTools)},
		{locales.GroupBlocks, of(listTools, headingTools)},
		{locales.GroupEditing, []shortcut{
			{ui.Cmd, ui.KeyF, locales.Find}, {ui.Cmd, ui.KeyH, locales.FindReplace}, {ui.Cmd, ui.KeyD, locales.SelectNext},
			{ui.Ctrl, ui.KeySpace, locales.ElementList},
			{ui.Cmd | ui.Shift, ui.KeyL, locales.SelectAllSame}, {ui.Cmd, ui.KeyZ, locales.Undo}, {ui.Cmd | ui.Shift, ui.KeyZ, locales.Redo},
		}},
	}
}

func (a *app) openHelp(page int) {
	a.helpPage.Set(page)
	a.help.Set(true)
}

var (
	helpPanel = s.Of(s.Width(920), s.MaxWidth(s.Percent(94)), s.Height(640), s.MaxHeight(s.Percent(90)), s.Padding(0), s.Gap(0),
		s.Align(s.Stretch), s.Overflow(s.Clip))
	helpSide = s.Of(s.Width(190), s.NoShrink(true), s.Padding(16, 10), s.Gap(2), s.Align(s.Stretch), s.Background(s.Palette.Surface),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	helpName = s.Of(s.FontSize(18), s.FontWeight(s.Bold), s.Padding(2, 10, 12, 10))
	helpLink = s.Of(s.Width(s.Fill), s.Padding(7, 10), s.Radius(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
	helpHere = s.Of(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.14))))
	helpMain  = s.Of(s.Grow(1), s.MinWidth(0), s.Shrink(1), s.Align(s.Stretch))
	helpHead  = s.Of(s.Width(s.Fill), s.Padding(12, 12, 12, 24), s.Gap(8), s.Align(s.Center), lineBelow)
	helpBody  = s.Of(s.Width(s.Fill), s.Padding(20, 24, 28, 24), s.Gap(20), s.Align(s.Stretch))
	helpTitle = s.Of(s.FontSize(20), s.FontWeight(s.Bold))
	helpGroup = s.Of(s.FontSize(14), s.FontWeight(s.Bold), s.Padding(0, 0, 4, 0))
	helpPair  = s.Of(s.Width(s.Fill), s.Columns(s.Repeat(2, s.Fr(1))), s.GapX(28), s.GapY(18), s.Align(s.Start))
	helpKey   = s.Of(s.Width(s.Fill), s.Gap(12), s.Padding(5, 0), s.Align(s.Center), lineBelow)
	helpCard  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14), s.Gap(6), s.Radius(8), s.Align(s.Start), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	helpTable = s.Of(s.Width(s.Fill), s.Columns(s.Tracks(s.Fr(1), s.Fr(1))), s.GapX(24), s.Padding(9, 0), s.Align(s.Center), lineBelow)
	helpCode  = s.Of(s.Font("monospace"), s.FontSize(13))
	muted     = s.TextColor(s.Palette.TextMuted)
	keycap    = s.Of(s.Font("monospace"), s.FontSize(12), s.Padding(1, 6), s.Radius(5), s.Background(s.Palette.Surface),
		s.BorderWidth(1, 1, 2, 1), s.BorderColor(s.Palette.Border))
	licenseBy = s.Of(s.Font("monospace"), s.FontSize(11))
)

// keycaps draws a shortcut as the keys to press.
func keycaps(keys string) {
	ui.Row().Style(s.Gap(3), s.NoShrink(true), s.Align(s.Center)).Label(keys).Children(func() {
		for _, key := range strings.Split(keys, "+") {
			ui.Text(key).Style(keycap)
		}
	})
}

// helpPage is a page of the help. Its show tells whether something of it matches the search.
type helpPage struct {
	name func() string
	show func(found func(string) bool) bool
}

// helpView is the help while it is open.
type helpView struct {
	app   *app
	query *ui.Signal[string]
	texts *ui.Signal[bool] // the full license texts show
	demo  *preview         // draws the examples of Markdown
	pages []helpPage
}

func (a *app) helpDialog() {
	ui.Dialog(a.help, func(panel ui.Element) {
		v := &helpView{app: a, query: ui.NewSignal(""), texts: ui.NewSignal(false), demo: newPreview(a.remote)}
		v.demo.configure("", options{Math: true, Mermaid: true})
		v.pages = []helpPage{
			{locales.HelpOverview, v.overview}, {locales.HelpShortcuts, v.shortcuts}, {locales.HelpMarkdown, v.markdown},
			{locales.HelpAbout, v.about}, {locales.HelpLicenses, v.licenses},
		}
		panel.Style(helpPanel).Label(locales.Help()).Children(func() {
			ui.Row().Style(fill, s.Gap(0), s.Align(s.Stretch)).Children(func() {
				v.side()
				ui.Column().Style(helpMain).Children(func() {
					ui.Row().Style(helpHead).Children(func() {
						ui.SearchField(v.query).Style(s.Grow(1))
						iconButton(iconClose, locales.Close).OnClick(func() { a.help.Set(false) })
					})
					ui.Dynamic(v.body)
				})
			})
		})
	})
}

func (v *helpView) searching() bool { return strings.TrimSpace(v.query.Get()) != "" }

// side lists the pages.
func (v *helpView) side() {
	ui.Column().Style(helpSide).Children(func() {
		ui.Text(locales.Help).Style(helpName)
		for i, page := range v.pages {
			ui.Text(page.name).Role(ui.RoleButton).
				Style(helpLink, s.When(func() bool { return v.app.helpPage.Get() == i && !v.searching() }, helpHere)).
				OnClick(func() {
					v.query.Set("")
					v.texts.Set(false)
					v.app.helpPage.Set(i)
				})
		}
		ui.Spacer()
		ui.Text("mdman "+version).Style(small, s.Padding(0, 10))
	})
}

// body shows the page, or what the search finds on all of them.
func (v *helpView) body() {
	if v.app.helpPage.Get() == helpLicenses && v.texts.Get() {
		v.licenseList()
		return
	}
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(helpBody).Children(func() {
			ui.Dynamic(func() {
				if !v.searching() {
					v.pages[v.app.helpPage.Get()].show(func(string) bool { return true })
					return
				}
				want := strings.ToLower(strings.TrimSpace(v.query.Get()))
				found := func(text string) bool { return strings.Contains(strings.ToLower(text), want) }
				hit := false
				for _, page := range v.pages {
					hit = page.show(found) || hit
				}
				if !hit {
					ui.Text(locales.HelpNothing).Style(muted)
				}
			})
		})
	})
}

func (v *helpView) overview(found func(string) bool) bool {
	type card struct{ title, text, keys string }
	var cards []card
	for _, c := range []card{
		{locales.HelpFilesTitle(), locales.HelpFiles(), ui.ShortcutText(ui.Cmd, ui.KeyO)},
		{locales.HelpWriteTitle(), locales.HelpWrite(), ui.ShortcutText(ui.Cmd, ui.KeyB)},
		{locales.HelpTablesTitle(), locales.HelpTables(), ""},
		{locales.HelpViewsTitle(), locales.HelpViews(), ""},
		{locales.HelpDrawTitle(), locales.HelpDraw(), ""},
		{locales.HelpFindTitle(), locales.HelpFind(), ui.ShortcutText(ui.Cmd, ui.KeyF)},
		{locales.HelpPrintTitle(), locales.HelpPrint(), ui.ShortcutText(ui.Cmd, ui.KeyP)},
	} {
		if found(c.title + " " + c.text + " " + c.keys) {
			cards = append(cards, c)
		}
	}
	if len(cards) == 0 {
		return false
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		if len(cards) > 5 {
			ui.Text(locales.HelpIntro).Style(muted)
		}
		ui.Box().Style(helpPair, s.GapX(14), s.GapY(14), s.Align(s.Stretch)).Children(func() {
			for _, c := range cards {
				ui.Column().Style(helpCard).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(c.title).Style(s.FontWeight(s.Bold), s.Grow(1), s.Shrink(1), s.MinWidth(0))
						if c.keys != "" {
							keycaps(c.keys)
						}
					})
					ui.Text(c.text).Style(muted, s.LineHeight(1.5))
				})
			}
		})
	})

	return true
}

func (v *helpView) shortcuts(found func(string) bool) bool {
	type group struct {
		name string
		keys []shortcut
	}
	var groups []group
	for _, g := range shortcutGroups() {
		now := group{name: g.name()}
		for _, k := range g.keys {
			if found(g.name() + " " + k.keys() + " " + k.name()) {
				now.keys = append(now.keys, k)
			}
		}
		if len(now.keys) > 0 {
			groups = append(groups, now)
		}
	}
	column := func(from int) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(22)).Children(func() {
			for i := from; i < len(groups); i += 2 {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Text(groups[i].name).Style(helpGroup)
					for _, k := range groups[i].keys {
						ui.Row().Style(helpKey).Children(func() {
							ui.Text(k.name()).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.FontSize(13))
							keycaps(k.keys())
						})
					}
				})
			}
		})
	}
	if len(groups) == 0 {
		return false
	}
	ui.Box().Style(helpPair).Children(func() {
		column(0)
		column(1)
	})

	return true
}

// markdown shows what to type and what comes of it.
func (v *helpView) markdown(found func(string) bool) bool {
	type example struct{ name, src string }
	var examples []example
	for _, e := range []example{
		{locales.Heading(), "## " + locales.Heading()},
		{locales.Bold(), "**" + locales.Bold() + "**"},
		{locales.Italic(), "_" + locales.Italic() + "_"},
		{locales.Strikethrough(), "~~" + locales.Strikethrough() + "~~"},
		{locales.InlineCode(), "`" + locales.InlineCode() + "`"},
		{locales.Link(), "[" + locales.Link() + "](https://example.com)"},
		{locales.Image(), "![" + locales.Image() + "](picture.png)"},
		{locales.BulletList(), "- A\n- B"},
		{locales.NumberedList(), "1. A\n2. B"},
		{locales.TaskList(), "- [x] A\n- [ ] B"},
		{locales.Blockquote(), "> " + locales.Blockquote()},
		{locales.Alert(), "> [!NOTE]\n> " + locales.Alert()},
		{locales.CodeBlock(), "```go\nfmt.Println(42)\n```"},
		{locales.Table(), "| A | B |\n|---|--:|\n| 1 | 2 |"},
		{locales.HorizontalRule(), "---"},
		{locales.InlineMath(), "$E = mc^2$"},
		{locales.MathBlock(), "$$\n\\frac{a}{b}\n$$"},
		{locales.InsertDiagram(), "```mermaid\nflowchart LR\n  A --> B\n```"},
	} {
		if found(e.name + " " + e.src) {
			examples = append(examples, e)
		}
	}
	if len(examples) == 0 {
		return false
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Box().Style(helpTable).Children(func() {
			ui.Text(locales.HelpYouType).Style(helpGroup)
			ui.Text(locales.HelpYouSee).Style(helpGroup)
		})
		for _, e := range examples {
			ui.Box().Style(helpTable).Children(func() {
				ui.Text(e.src).Style(helpCode)
				if strings.HasPrefix(e.src, "![") {
					ui.Text(e.name).Style(muted) // there is no such file to show
				} else {
					markdown.View(e.src, v.demo.opts)
				}
			})
		}
	})

	return true
}

func (v *helpView) about(found func(string) bool) bool {
	if !found("mdman " + version + " " + locales.HelpAbout() + " " + locales.HelpAbout1()) {
		return false
	}
	facts := [][2]string{
		{locales.HelpCommit(), buildCommit}, {locales.HelpBuilt(), buildTime}, {locales.HelpSystem(), runtime.GOOS + "/" + runtime.GOARCH},
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(18), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Image(appIcon).Label("mdman").Style(s.Width(104), s.Height(104), s.Margin(-16, -12, -16, -16)) // it has wide edges
			ui.Column().Style(s.Gap(3)).Children(func() {
				ui.Text("mdman").Style(helpTitle)
				ui.Text(locales.HelpVersion(version)).Style(muted)
			})
		})
		ui.Text(locales.HelpAbout1())
		ui.Box().Style(s.Columns(s.Tracks(s.FitContent(), s.FitContent())), s.GapX(20), s.GapY(6)).Children(func() {
			for _, f := range facts {
				ui.Text(f[0]).Style(muted)
				ui.Text(f[1]).Style(helpCode).Selectable()
			}
		})
		copied := ui.NewSignal(false)
		ui.Button(func() string {
			if copied.Get() {
				return locales.HelpCopied()
			}

			return locales.HelpCopyVersion()
		}).OnClick(func() {
			text := "mdman " + version
			for _, f := range facts {
				text += "\n" + f[0] + ": " + f[1]
			}
			v.app.ctx.WriteClipboardThen(text, func(err error) { copied.Set(err == nil) })
		})
		ui.Text("MIT, © 2026 nikolya, © 2025 Fathan").Style(small)
	})

	return true
}

func (v *helpView) licenses(found func(string) bool) bool {
	hit := false
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		for _, c := range components {
			if !found(c.name + " " + c.license) {
				continue
			}
			hit = true
			ui.Row().Style(helpKey, s.Padding(8, 0)).Children(func() {
				ui.Link(c.name, c.url)
				ui.Spacer()
				ui.Text(c.license).Style(small)
			})
		}
	})
	if !v.searching() {
		ui.Button(locales.HelpLicenseTexts).Style(s.AlignSelf(s.Start)).OnClick(func() { v.texts.Set(true) })
	}

	return hit
}

// licenseList shows the license texts, by paragraphs: there are thousands of lines.
func (v *helpView) licenseList() {
	ui.Button(locales.HelpBack).Style(s.AlignSelf(s.Start), s.Margin(14, 0, 10, 24)).OnClick(func() { v.texts.Set(false) })
	type part struct {
		n    int
		text string
	}
	var parts []part
	for i, text := range strings.Split(licenseTexts, "\n\n") {
		parts = append(parts, part{i, strings.Trim(text, "\n")})
	}
	shown := ui.NewMemoFunc(func() []part {
		want := strings.ToLower(strings.TrimSpace(v.query.Get()))
		if want == "" {
			return parts
		}
		var out []part
		for _, p := range parts {
			if strings.Contains(strings.ToLower(p.text), want) {
				out = append(out, p)
			}
		}

		return out
	}, nil)
	ui.List(shown, func(p part) int { return p.n }, func(p part, _ ui.ListRow) {
		ui.Text(p.text).Style(licenseBy, s.Width(s.Fill), s.Padding(4, 24))
	}).EstimatedRowHeight(60).Selectable().Label(locales.HelpLicenseTexts()).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
}
