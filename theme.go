package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// The colors are those of GitHub.
var (
	lightTheme = themed(ui.LightTheme(), palette{
		back: "#ffffff", bar: "#f6f8fa", hover: "#eaeef2", press: "#d0d7de", line: "#d0d7de",
		text: "#1f2328", muted: "#59636e", accent: "#0969da", accentHover: "#0860ca", onAccent: "#ffffff",
		warning: "#9a6700", danger: "#cf222e", success: "#1a7f37",
	})
	darkTheme = themed(ui.DarkTheme(), palette{
		back: "#0d1117", bar: "#161b22", hover: "#21262d", press: "#30363d", line: "#30363d",
		text: "#e6edf3", muted: "#8b949e", accent: "#58a6ff", accentHover: "#79c0ff", onAccent: "#0d1117",
		warning: "#d29922", danger: "#f85149", success: "#3fb950",
	})
)

// linkTheme makes the links of documents stand out: those of MyGo are muted.
var linkTheme = &markdown.Theme{Link: s.Palette.Accent}

type palette struct {
	back, bar, hover, press, line, text, muted, accent, accentHover, onAccent, warning, danger, success string
}

func themed(t *ui.Theme, p palette) *ui.Theme {
	t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = s.Hex(p.back), s.Hex(p.bar), s.Hex(p.hover), s.Hex(p.press)
	t.Border, t.Text, t.TextMuted = s.Hex(p.line), s.Hex(p.text), s.Hex(p.muted)
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = s.Hex(p.accent), s.Hex(p.accentHover), s.Hex(p.accent), s.Hex(p.onAccent)
	t.Warning, t.Danger, t.Success = s.Hex(p.warning), s.Hex(p.danger), s.Hex(p.success)
	t.Selection, t.Focus = s.Hex(p.accent).Alpha(0.3), s.Hex(p.accent).Alpha(0.6)
	t.MenuHighlight, t.MenuHighlightText = s.Hex(p.hover), s.Hex(p.text)

	return t
}

// previewTheme is the theme of the preview, or nil when it is that of the window.
func (a *app) previewTheme() *ui.Theme {
	switch a.settings.themePreview.Get() {
	case themeLight:
		return lightTheme
	case themeDark:
		return darkTheme
	}

	return nil
}
