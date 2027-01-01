package main

import (
	"path/filepath"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FanSoftLab/mdman/locales"
)

// The panels at the right, one at a time.
const (
	panelNone = iota
	panelTOC
	panelRecent
	panelSettings
)

var (
	panelStyle   = s.Of(s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Surface), s.NoShrink(true))
	panelHead    = s.Of(s.Width(s.Fill), s.Padding(6, 8, 6, 14), s.Gap(4), s.Align(s.Center))
	panelBody    = s.Of(s.Width(s.Fill), s.Padding(6, 14, 16, 14), s.Gap(14), s.Align(s.Stretch))
	panelSection = s.Of(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch), s.Padding(0, 0, 14, 0), lineBelow)
	sectionName  = s.Of(s.FontSize(13), s.FontWeight(s.Bold))
	switchRow    = s.Of(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.MinHeight(24), s.Cursor(s.CursorPointer))
	panelEmpty   = s.Of(s.Padding(6, 14))
	field        = s.Of(s.Width(s.Fill), s.Gap(5), s.Align(s.Stretch))
	fieldName    = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	handle       = s.Of(s.Width(5), s.Height(s.Fill), s.NoShrink(true), s.Cursor(s.CursorResizeColumn), s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.Accent.Alpha(0.4))))
	tocRow    = s.Of(s.Width(s.Fill), s.Padding(4, 10), s.Radius(5), s.Hover(s.Background(s.Palette.SurfaceHover)))
	tocActive = s.Of(s.Background(s.Palette.Accent.Alpha(0.15)), s.TextColor(s.Palette.Accent))
	listStyle = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(0, 4, 8, 4))
	recentRow = s.Of(s.Width(s.Fill), s.Padding(6, 10), s.Gap(2), s.Radius(5), s.Align(s.Start), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	oneLine = s.Of(s.SingleLine(true), s.MaxWidth(s.Percent(100)))
)

// panelButton opens a panel, or closes it when it is open.
func (a *app) panelButton(panel int, icon *ui.SVG, label func() string) {
	now := a.settings.panel
	iconButton(icon, label).Style(toolOn).Checked(func() bool { return now.Get() == panel }).OnClick(func() {
		if now.Peek() == panel {
			now.Set(panelNone)
		} else {
			now.Set(panel)
		}
	})
}

func (a *app) panels() {
	now := a.settings.panel
	ui.Show(func() bool { return now.Get() != panelNone }, func() {
		a.resizeHandle()
		ui.Column().Style(panelStyle, s.Dynamic(func() s.Attr { return s.Width(a.settings.panelW.Get()) })).Children(func() {
			ui.Dynamic(func() {
				switch now.Get() {
				case panelTOC:
					a.panelTitle(locales.Toc, nil)
					a.contents()
				case panelRecent:
					a.panelTitle(locales.Recent, func() {
						ui.Show(func() bool { return len(a.recents.files.Get()) > 0 }, func() {
							ui.Button(locales.RecentClear).Style(s.Padding(3, 8), s.FontSize(12)).OnClick(func() {
								if err := a.recents.set(nil); err != nil {
									a.fail(locales.FailSettings(), err)
								}
							})
						})
					})
					a.recentFiles()
				case panelSettings:
					a.panelTitle(locales.Settings, nil)
					a.settingsPanel()
				}
			})
		})
	})
}

// resizeHandle is the edge of the panel, which the user drags.
func (a *app) resizeHandle() {
	width := a.settings.panelW
	set := func(w float32) { width.Set(min(max(w, 150), 600)) }
	var from, at float32
	dragging := false
	ui.Box().Style(handle).OnPointer(func(e ui.PointerEvent) {
		switch {
		case e.Kind == ui.PointerPress && e.Button == 0:
			if e.Clicks == 2 {
				set(panelWidth)
				return
			}
			dragging, from, at = true, width.Peek(), e.Window.X
		case e.Kind == ui.PointerMove && dragging:
			set(from + at - e.Window.X)
		case e.Kind == ui.PointerRelease || e.Kind == ui.PointerCancel:
			dragging = false
		}
	})
}

func (a *app) panelTitle(title func() string, more func()) {
	ui.Row().Style(panelHead).Children(func() {
		ui.Text(title).Style(sideTitle)
		if more != nil {
			more()
		}
		iconButton(iconClose, locales.Close).OnClick(func() { a.settings.panel.Set(panelNone) })
	})
}

// contents is the table of contents of the document in front.
func (a *app) contents() {
	ui.Dynamic(func() {
		d := a.current.Get()
		toc := d.preview.toc
		ui.Show(func() bool { return len(toc.Get()) == 0 }, func() {
			ui.Text(locales.TocEmpty).Style(small, panelEmpty)
		}, func() {
			active := ui.NewMemo(d.heading)
			ui.List(toc, func(h heading) string { return h.slug }, func(h heading, _ ui.ListRow) {
				ui.Text(h.text).Style(tocRow, oneLine, s.FontSize(13), s.PaddingLeft(float32(10+(h.level-1)*12)),
					s.When(func() bool { return active.Get() == h.slug }, tocActive)).
					Role(ui.RoleButton).Tooltip(h.text).OnClick(func() { d.goToHeading(h) })
			}).Label(locales.Toc()).Style(listStyle)
		})
	})
}

func (a *app) recentFiles() {
	files := a.recents.files
	ui.Show(func() bool { return len(files.Get()) == 0 }, func() {
		ui.Text(locales.RecentEmpty).Style(small, panelEmpty)
	}, func() {
		ui.List(files, func(f recentFile) string { return f.Path }, func(f recentFile, _ ui.ListRow) {
			ui.Column().Style(recentRow).Role(ui.RoleButton).Label(f.Name).Tooltip(f.Path).
				OnClick(func() { a.load(f.Path, "") }).Children(func() {
				ui.Text(f.Name).Style(oneLine)
				ui.Text(shortPath(filepath.Dir(f.Path))).Style(small, oneLine)
				ui.Text(func() string {
					return i18n.FormatDate(ui.Current().Locale(), time.UnixMilli(f.OpenedAt), i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle})
				}).Style(small, oneLine)
			})
		}).Label(locales.Recent()).Style(listStyle)
	})
}

func (a *app) settingsPanel() {
	st := a.settings
	themeName := func(system func() string) func(string) string {
		return func(v string) string {
			switch v {
			case themeLight:
				return locales.ThemeLight()
			case themeDark:
				return locales.ThemeDark()
			}

			return system()
		}
	}
	choice := func(name func() string, value *ui.Signal[string], options []string, say func(string) string) {
		ui.Column().Style(field).Children(func() {
			ui.Text(name).Style(fieldName)
			ui.SelectNamed(value, options, say).Label(name())
		})
	}
	section := func(name func() string, fields func()) {
		ui.Column().Style(panelSection).Children(func() {
			ui.Text(name).Style(sectionName)
			fields()
		})
	}
	turn := func(on *ui.Signal[bool], name func() string) {
		ui.Row().Style(switchRow).OnClick(func() { on.Set(!on.Peek()) }).Children(func() {
			ui.Text(name).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.FontSize(13))
			ui.Switch(on, "").Label(name())
		})
	}
	themes := []string{themeSystem, themeLight, themeDark}

	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(panelBody).Children(func() {
			section(locales.SectionLook, func() {
				choice(locales.ThemeApp, st.themeApp, themes, themeName(locales.ThemeSystem))
				choice(locales.ThemePreview, st.themePreview, themes, themeName(locales.ThemeSame))
				choice(locales.Language, st.locale, []string{"", "en", "uk"}, func(tag string) string {
					switch tag {
					case "en":
						return "English"
					case "uk":
						return "Українська"
					}

					return locales.ThemeSystem()
				})
				turn(st.autoHide, locales.AutoHide)
			})
			section(locales.ModeEditor, func() {
				turn(st.wrap, locales.WordWrap)
				turn(st.sync, locales.SyncScroll)
			})
			section(locales.ModePreview, func() {
				turn(st.math, locales.RenderMath)
				turn(st.mermaid, locales.RenderMermaid)
				turn(st.remote, locales.RemoteImages)
				ui.Text(locales.RemoteImagesHint).Style(small)
			})
			section(locales.SectionFiles, func() {
				ui.Column().Style(field).Children(func() {
					ui.Text(locales.RecentMax).Style(fieldName)
					ui.NumberInput(st.recentMax, 1, 1000, 1).Label(locales.RecentMax())
				})
			})
			ui.Button(locales.ResetLayout).OnClick(a.resetLayout)
		})
	})
}
