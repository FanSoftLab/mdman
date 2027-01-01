package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

// Values of the theme settings.
const (
	themeSystem = "system" // for the preview: the same as the app
	themeLight  = "light"
	themeDark   = "dark"
)

// Modes of the window.
const (
	modeEditor = iota
	modeBoth
	modePreview
)

var modeNames = []string{"editor", "split", "preview"}

// Sizes of the panels, in DIPs, and the share of the editor, in percent.
const (
	sidebarWidth = 250
	panelWidth   = 280
	editorShare  = 50
)

// options is how documents look: a change in them shows in all the tabs.
type options struct {
	Wrap, Math, Mermaid, RemoteImages bool
}

// settings are what settings.json keeps, as the window shows it.
type settings struct {
	wrap, sync, math, mermaid, remote *ui.Signal[bool]
	autoHide, sidebar                 *ui.Signal[bool]

	mode                        *ui.Signal[int]
	themeApp, themePreview      *ui.Signal[string]
	locale                      *ui.Signal[string] // empty: the system's
	recentMax                   *ui.Signal[float64]
	sidebarWidth, split, panelW *ui.Signal[float32]
	panel                       *ui.Signal[int]
	workspace                   *ui.Signal[string]

	session session

	path string // of settings.json; nothing is kept when empty
	// kept is the file as read: the keys this version does not know, as those of
	// an older one, stay in it.
	kept map[string]json.RawMessage
}

// session is the tabs to open again at the next start.
type session struct {
	Tabs   []sessionTab `json:"tabs"`
	Active string       `json:"activeTabId"`
}

type sessionTab struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Path  string `json:"path"`
}

// newSettings reads the file at path. What is missing or damaged in it gets its
// default.
func newSettings(path string) *settings {
	st := &settings{path: path, kept: map[string]json.RawMessage{}}
	if data, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(data, &st.kept) != nil || st.kept == nil {
			st.kept = map[string]json.RawMessage{}
		}
	}

	themes := func(v string) bool { return v == themeSystem || v == themeLight || v == themeDark }
	within := func(lo, hi float32) func(float32) bool { return func(v float32) bool { return v >= lo && v <= hi } }

	st.wrap = ui.NewSignal(read(st, "wordWrap", true, nil))
	st.sync = ui.NewSignal(read(st, "syncScroll", true, nil))
	st.math = ui.NewSignal(read(st, "math", true, nil))
	st.mermaid = ui.NewSignal(read(st, "mermaid", true, nil))
	st.remote = ui.NewSignal(read(st, "remoteImages", true, nil))
	st.autoHide = ui.NewSignal(read(st, "autoHideUI", false, nil))
	st.sidebar = ui.NewSignal(read(st, "showDesktopSidebar", true, nil))
	st.themeApp = ui.NewSignal(read(st, "themeApp", themeSystem, themes))
	st.themePreview = ui.NewSignal(read(st, "themePreview", themeSystem, themes))
	st.locale = ui.NewSignal(read(st, "locale", "", func(v string) bool { return v == "en" || v == "uk" }))
	st.recentMax = ui.NewSignal(read(st, "recentFileMax", 20.0, func(v float64) bool { return v >= 1 && v <= 1000 }))
	st.sidebarWidth = ui.NewSignal(read(st, "sidebarWidth", float32(sidebarWidth), within(150, 500)))
	st.split = ui.NewSignal(read(st, "editorWidthPercent", float32(editorShare), within(20, 80)))
	st.panelW = ui.NewSignal(read(st, "tocWidth", float32(panelWidth), within(150, 600)))
	st.workspace = ui.NewSignal(read(st, "workspace", "", nil))
	st.session = read(st, "session", session{}, nil)

	mode := modeBoth
	if read(st, "viewOnlyMode", false, nil) { // of earlier builds
		mode = modePreview
	}
	name := read(st, "viewMode", "", nil)
	for i, known := range modeNames {
		if name == known {
			mode = i
		}
	}
	st.mode = ui.NewSignal(mode)

	panel := panelNone
	if read(st, "showTOC", false, nil) {
		panel = panelTOC
	}
	st.panel = ui.NewSignal(panel)

	return st
}

// read returns the value kept under key, or fallback when there is none that ok
// accepts.
func read[T any](st *settings, key string, fallback T, ok func(T) bool) T {
	raw, found := st.kept[key]
	if !found || string(raw) == "null" {
		return fallback
	}
	var v T
	if json.Unmarshal(raw, &v) != nil || ok != nil && !ok(v) {
		return fallback
	}

	return v
}

func (st *settings) look() options {
	return options{Wrap: st.wrap.Get(), Math: st.math.Get(), Mermaid: st.mermaid.Get(), RemoteImages: st.remote.Get()}
}

// values returns what the file keeps, all but the session.
func (st *settings) values() map[string]any {
	return map[string]any{
		"wordWrap": st.wrap.Get(), "syncScroll": st.sync.Get(), "math": st.math.Get(), "mermaid": st.mermaid.Get(),
		"remoteImages": st.remote.Get(), "autoHideUI": st.autoHide.Get(), "showDesktopSidebar": st.sidebar.Get(),
		"themeApp": st.themeApp.Get(), "themePreview": st.themePreview.Get(), "locale": st.locale.Get(),
		"recentFileMax": st.recentMax.Get(), "sidebarWidth": st.sidebarWidth.Get(), "editorWidthPercent": st.split.Get(),
		"tocWidth": st.panelW.Get(), "workspace": st.workspace.Get(), "viewMode": modeNames[st.mode.Get()],
		"viewOnlyMode": st.mode.Get() == modePreview, "showTOC": st.panel.Get() == panelTOC,
	}
}

func (st *settings) save() error {
	if st.path == "" {
		return nil
	}
	values := ui.Untrack(st.values)
	values["session"] = st.session
	if values["locale"] == "" {
		delete(values, "locale")
	}
	for key, v := range values {
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		st.kept[key] = raw
	}

	return writeJSON(st.path, st.kept)
}

// writeJSON keeps v in a file that only the user may read.
func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	_, err = writeFile(path, append(data, '\n'), time.Time{}, 0o600)

	return err
}

// configDir is the folder of the settings, or empty when there is no such place.
func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}

	return filepath.Join(dir, "mdman")
}

// inherit copies the settings and the recent files of an mdman installed
// outside the Flatpak, which has a folder of its own, at its first start.
func inherit(dir string) {
	home, err := os.UserHomeDir()
	if os.Getenv("FLATPAK_ID") == "" || dir == "" || err != nil {
		return
	}
	copyMissing(filepath.Join(home, ".config", "mdman"), dir)
}

func copyMissing(from, to string) {
	if _, err := os.Stat(filepath.Join(to, "settings.json")); err == nil {
		return
	}
	for _, name := range []string{"settings.json", "recent.json", "window.json"} {
		data, err := os.ReadFile(filepath.Join(from, name))
		if err != nil || !json.Valid(data) {
			continue
		}
		if os.MkdirAll(to, 0o700) == nil {
			_, _ = writeFile(filepath.Join(to, name), data, time.Time{}, 0o600)
		}
	}
}
