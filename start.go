package main

import (
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FanSoftLab/mdman/locales"
)

const startRecents = 5

var (
	startBack  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24), s.Background(s.Palette.Background))
	startBox   = s.Of(s.Width(s.Fill), s.MaxWidth(340), s.Gap(18), s.Align(s.Stretch))
	startTitle = s.Of(s.FontSize(20), s.FontWeight(s.Bold))
	startRow   = s.Of(s.Width(s.Fill), s.Gap(10), s.Padding(7, 10), s.Radius(6), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	startIcon = s.Of(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
)

// startPage is in the place of the preview of a new document.
func (a *app) startPage() {
	row := func(icon *ui.SVG, name string, run func(), end func()) {
		ui.Row().Style(startRow).Role(ui.RoleButton).Label(name).OnClick(run).Children(func() {
			ui.Icon(icon).Style(startIcon)
			ui.Text(name).Style(s.Grow(1), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
			end()
		})
	}
	ui.Column().Style(startBack).Children(func() {
		ui.Column().Style(startBox).Children(func() {
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text(locales.StartTitle).Style(startTitle)
				ui.Text(locales.StartHint).Style(s.TextColor(s.Palette.TextMuted))
			})
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				row(iconFile, locales.OpenFile(), a.open, func() { keycaps(ui.ShortcutText(ui.Cmd, ui.KeyO)) })
				row(iconFolder, locales.OpenFolder(), a.sidebar.choose, func() {})
			})
			ui.Dynamic(func() {
				files := a.recents.files.Get()
				if len(files) == 0 {
					return
				}
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Text(locales.Recent).Style(small, s.Padding(0, 10, 6, 10))
					for _, f := range files[:min(len(files), startRecents)] {
						row(iconRecent, f.Name, func() { a.load(f.Path, "") }, func() {
							ui.Text(shortPath(filepath.Dir(f.Path))).Style(small, s.SingleLine(true), s.MaxWidth(150), s.Shrink(1))
						})
					}
				})
			})
		})
	})
}

// shortPath writes ~ for the home folder of the user.
func shortPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if rest, ok := strings.CutPrefix(path, home); ok && (rest == "" || os.IsPathSeparator(rest[0])) {
		return "~" + rest
	}

	return path
}
