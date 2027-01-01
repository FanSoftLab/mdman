package main

import (
	"encoding/json"
	"image"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (a *app) text() string { return a.doc().editor.Buffer.Snapshot().String() }

func TestToolbarAndKeys(t *testing.T) {
	a, tt := openApp(t, "word")
	a.doc().editor.Select(0, 4)
	if err := tt.Click("Bold (Ctrl+B)"); err != nil {
		t.Fatal(err)
	}
	if a.text() != "**word**" {
		t.Errorf("the button made %q", a.text())
	}
	// The button gives the keyboard back.
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Key(ui.Cmd|ui.Alt, ui.Key2)
	tt.Key(ui.Cmd, ui.KeyPeriod)
	if a.text() != "- ## word" {
		t.Errorf("the keys made %q", a.text())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.text() != "## word" {
		t.Errorf("undo made %q", a.text())
	}
	a.doc().editor.Select(5, 5)
	tt.Key(ui.Cmd, ui.KeyK)
	if a.text() != "## [word](url)" {
		t.Errorf("Ctrl+K made %q", a.text())
	}

	a.settings.mode.Set(modePreview)
	settle(t, a, tt)
	before := a.text()
	_ = tt.Click("Bold (Ctrl+B)")
	if a.text() != before {
		t.Error("the toolbar edits a text that does not show")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestToolOfKey(t *testing.T) {
	for _, ev := range []editor.InputEvent{
		{Kind: editor.InputKeyDown, Mods: ui.Cmd | ui.Shift, Key: ui.KeyPeriod},
		{Kind: editor.InputKeyDown, Mods: ui.Cmd | ui.Shift, Code: ui.CodePeriod}, // typed as >
	} {
		if tool, ok := toolFor(ev); !ok || tool.label() != "Numbered list" {
			t.Errorf("%+v: %v", ev, ok)
		}
	}
	if _, ok := toolFor(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Shift, Key: ui.KeyB}); ok {
		t.Error("Shift+B is a letter")
	}
}

func TestCompletions(t *testing.T) {
	a, tt := openApp(t, "")
	_ = tt.Focus("Document text")
	tt.Type("##")
	tt.Key(ui.Ctrl, ui.KeySpace)
	tt.Frame()
	if !has(tt, "## …") {
		t.Fatalf("no list: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if a.text() != "## " {
		t.Errorf("chose %q", a.text())
	}
}

func TestExplorer(t *testing.T) {
	dir := folder(t, map[string]string{
		"b.md": "bee", "A.md": "a", "pic.png": "x", ".hidden.md": "h", "sub/deep.md": "# Deep", "Zed/z.markdown": "z",
	})
	a, tt := openApp(t, "")
	if !has(tt, "Open a folder to browse") {
		t.Errorf("no hint: %q", tt.Texts())
	}
	a.loadAll([]string{dir})
	tt.Frame()
	if got := a.settings.workspace.Peek(); got != dir {
		t.Fatalf("workspace %q", got)
	}
	var names []string
	for _, n := range a.sidebar.roots.Peek() {
		names = append(names, filepath.Base(n.path))
	}
	if want := []string{"sub", "Zed", "A.md", "b.md"}; !slices.Equal(names, want) {
		t.Errorf("shows %q, want %q", names, want)
	}
	if err := tt.Click("sub"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("deep.md"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	settle(t, a, tt)
	if a.text() != "# Deep" || a.sidebar.chosen.Peek() != a.doc().path.Peek() {
		t.Errorf("opened %q, chosen %q", a.text(), a.sidebar.chosen.Peek())
	}

	if err := os.WriteFile(filepath.Join(dir, "new.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !has(tt, "new.md") || !has(tt, "deep.md") {
		t.Errorf("after a refresh: %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestContents(t *testing.T) {
	a, tt := openApp(t, synthDoc(40_000))
	if err := tt.Click("Table of contents"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	d := a.doc()
	toc := d.preview.toc.Peek()
	if len(toc) < 50 || toc[1].text != "Section 1" || toc[1].level != 2 {
		t.Fatalf("%d headings: %+v", len(toc), toc[:2])
	}
	lines := strings.Split(a.text(), "\n")
	for _, h := range toc {
		if lines[h.line] != "## "+h.text {
			t.Fatalf("%q is not on line %d: %q", h.text, h.line, lines[h.line])
		}
	}
	for _, mode := range []int{modeBoth, modeEditor, modePreview} {
		a.settings.mode.Set(mode)
		settle(t, a, tt)
		d.goToHeading(toc[20])
		for range 12 {
			tt.Frame()
		}
		if got := ui.Untrack(d.heading); got != toc[20].slug {
			t.Errorf("mode %d: under %q, want %q", mode, got, toc[20].slug)
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.settings.panel.Peek() != panelNone {
		t.Error("Escape did not close the panel")
	}
}

// A document with footnotes is one block: its headings are found inside it.
func TestContentsInOneBlock(t *testing.T) {
	a, tt := openApp(t, "\n# First\n\nnote[^1]\n\n"+strings.Repeat("text\n\n", 80)+"## Second\n\n"+strings.Repeat("more\n\n", 80)+"[^1]: the note\n")
	a.settings.mode.Set(modePreview)
	settle(t, a, tt)
	if n := len(a.doc().preview.blocks.Peek()); n != 1 {
		t.Fatalf("%d blocks", n)
	}
	toc := a.doc().preview.toc.Peek()
	if got := a.doc().preview.part(toc[0]); got != 0 {
		t.Errorf("the first heading is %v down", got)
	}
	a.doc().goTo("second")
	for range 12 {
		tt.Frame()
	}
	r, ok := tt.Find("Second")
	if !ok || r.Y < 0 || r.Y > 700 {
		t.Errorf("the heading is at %v (%v)", r, ok)
	}
}

func TestFindInPreview(t *testing.T) {
	a, tt := openApp(t, synthDoc(60_000)+"\n\nneedle and [needle](https://example.com/needle)\n\n```\nNEEDLE\n```\n")
	a.settings.mode.Set(modePreview)
	settle(t, a, tt)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	tt.Type("needle")
	for range 12 {
		tt.Frame()
	}
	if !has(tt, "1 of 3") {
		t.Errorf("no count: %q", tt.Texts())
	}
	if !has(tt, "needle and") {
		t.Error("the match is out of view")
	}
	a.settings.mode.Set(modeBoth)
	settle(t, a, tt)
	if a.find.open.Peek() {
		t.Error("the bar of the preview stays beside the editor")
	}
	tt.Key(ui.Cmd, ui.KeyH)
	tt.Frame()
	if !has(tt, "Replace") {
		t.Errorf("no replace: %q", tt.Texts())
	}
}

func TestRecent(t *testing.T) {
	dir := folder(t, map[string]string{"a.md": "a", "b.md": "b"})
	conf := t.TempDir()
	a := newApp(conf)
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	tt.Frame()
	a.settings.recentMax.Set(1)
	a.loadAll([]string{filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")})
	a.settings.panel.Set(panelRecent)
	settle(t, a, tt)
	if got := newRecents(filepath.Join(conf, "recent.json")).files.Peek(); len(got) != 1 || got[0].Name != "b.md" {
		t.Errorf("kept %+v", got)
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !has(tt, "No recent files") {
		t.Errorf("not cleared: %q", tt.Texts())
	}
	if data, _ := os.ReadFile(filepath.Join(conf, "recent.json")); strings.TrimSpace(string(data)) != "[]" {
		t.Errorf("the file keeps %s", data)
	}
}

// The settings of earlier builds are taken over, and its keys stay.
func TestOldSettings(t *testing.T) {
	files := folder(t, map[string]string{"a.md": "a", "b.md": "b"})
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	pathOf := func(name string) string { return filepath.Join(files, name) }
	old, err := json.Marshal(map[string]any{
		"themeApp": "dark", "themePreview": "neon", "locale": "uk", "recentFileMax": 7, "remoteImages": false, "viewOnlyMode": true,
		"sidebarWidth": 9999, "editorWidthPercent": 40, "showTOC": true, "mystery": map[string]any{"x": 1},
		"session": map[string]any{"activeTabId": "q", "tabs": []any{
			map[string]any{"id": "q", "title": "a.md", "path": pathOf("a.md")}, map[string]any{"id": "w", "title": "gone", "path": pathOf("gone.md")},
			map[string]any{"id": "e", "title": "b.md", "path": pathOf("b.md")},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}

	a := newApp(dir)
	st := a.settings
	if st.themeApp.Peek() != "dark" || st.themePreview.Peek() != "system" || st.locale.Peek() != "uk" || st.recentMax.Peek() != 7 ||
		st.remote.Peek() || st.mode.Peek() != modePreview || st.sidebarWidth.Peek() != sidebarWidth || st.split.Peek() != 40 || st.panel.Peek() != panelTOC {
		t.Errorf("read %v", ui.Untrack(st.values))
	}
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	tt.Frame()
	a.start(nil)
	settle(t, a, tt)
	if got := a.names(); !slices.Equal(got, []string{"a.md", "b.md"}) || a.text() != "a" {
		t.Errorf("tabs %q, in front %q", got, a.text())
	}
	st.mode.Set(modeEditor)
	tt.Advance(time.Second)

	var kept map[string]any
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &kept); err != nil {
		t.Fatal(err)
	}
	if kept["mystery"] == nil || kept["viewMode"] != "editor" || kept["viewOnlyMode"] != false || kept["locale"] != "uk" {
		t.Errorf("kept %s", data)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode())
	}
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := newSettings(path); got.themeApp.Peek() != themeSystem || !got.remote.Peek() {
		t.Error("a broken file changed the defaults")
	}
}

func TestCopyMissing(t *testing.T) {
	from := folder(t, map[string]string{"settings.json": `{"locale":"uk"}`, "recent.json": "{broken"})
	to := filepath.Join(t.TempDir(), "mdman")
	copyMissing(from, to)
	if got, _ := os.ReadFile(filepath.Join(to, "settings.json")); string(got) != `{"locale":"uk"}` {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat(filepath.Join(to, "recent.json")); err == nil {
		t.Error("a broken file was copied")
	}
	if err := os.WriteFile(filepath.Join(to, "settings.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	copyMissing(from, to)
	if got, _ := os.ReadFile(filepath.Join(to, "settings.json")); string(got) != "{}" {
		t.Error("settings in use were replaced")
	}
}

func TestReloadsFromDisk(t *testing.T) {
	path := filepath.Join(folder(t, map[string]string{"a.md": "one\n\ntwo\n"}), "a.md")
	a, tt := openApp(t, "")
	a.load(path, "")
	settle(t, a, tt)
	change := func(text string, after time.Duration) {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(after)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2 * time.Second)
		time.Sleep(50 * time.Millisecond)
		settle(t, a, tt)
	}
	change("one\n\nthree\n", time.Second)
	if a.text() != "one\n\nthree\n" || a.doc().editor.Buffer.Modified() {
		t.Errorf("shows %q, modified %v", a.text(), a.doc().editor.Buffer.Modified())
	}
	a.doc().editor.Select(0, 0)
	_ = tt.Focus("Document text")
	tt.Type("my ")
	change("other\n", 3*time.Second)
	if a.text() != "my one\n\nthree\n" {
		t.Errorf("changes of the user were lost: %q", a.text())
	}
}

func TestLanguage(t *testing.T) {
	a, tt := openApp(t, "# One")
	a.settings.panel.Set(panelSettings)
	tt.Frame()
	tt.SetLocale("uk")
	tt.Advance(time.Second)
	for _, want := range []string{"Налаштування", "Провідник", "Тема програми", "Редактор", "1 рядок", "Рядок 1, стовпець 1"} {
		if !has(tt, want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	for _, bad := range []string{"Settings", "Explorer", "Word wrap", "Bold", "Split"} {
		if has(tt, bad) {
			t.Errorf("%q is still in English", bad)
		}
	}
}

func TestHelp(t *testing.T) {
	a, tt := openApp(t, "")
	tt.Key(ui.Shift, ui.KeyF1)
	tt.Advance(time.Second)
	if !has(tt, "Ctrl+K") || !has(tt, "Select the next occurrence") {
		t.Errorf("no shortcuts: %q", tt.Texts())
	}
	a.helpPage.Set(helpLicenses)
	tt.Advance(time.Second)
	if err := tt.Click("Full license texts"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !has(tt, "The license of mdman") {
		t.Errorf("no license texts: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if a.help.Peek() {
		t.Error("Escape did not close the help")
	}
}

// Each place that shows a drawing is painted once the pixels are there, not only
// the one that asked for them.
func TestDrawingInTwoPlaces(t *testing.T) {
	d := drawing{svg: ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40"><rect width="40" height="40" fill="#f00"/></svg>`))}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			d.element(40, 40, 0)
			d.element(40, 40, 0)
		})
	}, 100, 100)
	defer tt.Close()
	for range 50 {
		tt.Frame()
		if d.pixels != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	for _, y := range []int{20, 60} {
		if r, g, _, _ := tt.Image().At(50, y).RGBA(); r < 0xf000 || g > 0x1000 {
			t.Errorf("nothing drawn at %d", y)
		}
	}
}

func TestHelpSearch(t *testing.T) {
	a, tt := openApp(t, "")
	tt.Key(0, ui.KeyF1)
	tt.Advance(time.Second)
	tt.Type("table")
	tt.Advance(time.Second)
	if !has(tt, "|---|") || has(tt, "Ctrl+Tab") {
		t.Errorf("found %q", tt.Texts())
	}
	if err := tt.Click("About"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.helpPage.Peek() != helpAbout || !has(tt, "Copy version details") {
		t.Errorf("no page: %q", tt.Texts())
	}
}

func TestNarrowWindow(t *testing.T) {
	a := newApp("")
	tt := ui.NewTester(a.view, 900, 600)
	defer tt.Close()
	tt.Frame()
	a.settings.panel.Set(panelSettings)
	tt.Advance(time.Second)
	if !ui.Untrack(a.crowded) {
		t.Error("the sidebar takes the room of the text")
	}
	if err := tt.Click("Show or hide the explorer"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.settings.panel.Peek() != panelNone || !a.settings.sidebar.Peek() {
		t.Error("the button did not bring the explorer")
	}
}

func TestAutoHide(t *testing.T) {
	a, tt := openApp(t, "text")
	a.settings.autoHide.Set(true)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Settings"); ok {
		t.Error("the toolbar still shows")
	}
	tt.MoveTo(ui.Point{X: 500, Y: 2})
	tt.Advance(time.Second)
	if _, ok := tt.Find("Settings"); !ok {
		t.Error("the top edge did not bring the toolbar")
	}
	tt.MoveTo(ui.Point{X: 500, Y: 400})
	tt.Advance(time.Second)
	if _, ok := tt.Find("Settings"); ok {
		t.Error("the toolbar stays")
	}
	a.resetLayout()
	tt.Advance(time.Second)
	if _, ok := tt.Find("Settings"); !ok {
		t.Error("a reset did not bring the toolbar")
	}
}

func TestNetworkPaths(t *testing.T) {
	for _, path := range []string{`\\host\share\x.md`, "//host/share/x.md", `/\host\x.md`, `\??\UNC\host\x.md`} {
		if !isNetworkPath(path) {
			t.Errorf("%q passes", path)
		}
		if _, err := findLinked(t.TempDir(), path); err == nil {
			t.Errorf("%q is opened", path)
		}
	}
	p := newPreview(newRemoteImages(isPublic))
	for _, src := range []string{"//host/x.png", `\\host\x.png`, "%5C%5Chost%5Cx.png", "%2F%2Fhost/x.png"} {
		if _, err := p.loader(t.TempDir(), false)(src); err == nil {
			t.Errorf("image %q is opened", src)
		}
	}
}

func TestWriteFile(t *testing.T) {
	dir := folder(t, map[string]string{"real.md": "old", "locked.md": "old"})
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(filepath.Join(dir, "real.md"), link); err != nil {
		t.Skip("no symbolic links")
	}
	if _, err := writeFile(link, []byte("new"), time.Time{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("the link was replaced")
	}
	if os.Geteuid() == 0 {
		t.Skip("root writes anywhere")
	}
	if err := os.Chmod(filepath.Join(dir, "locked.md"), 0o400); err != nil {
		t.Fatal(err)
	}
	if _, err := writeFile(filepath.Join(dir, "locked.md"), []byte("new"), time.Time{}, 0o644); err == nil {
		t.Error("a file made read-only was replaced")
	}
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // the test is about a folder that cannot be written
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(dir, 0o700) }() //nolint:gosec // a folder needs its x
	if _, err := writeFile(filepath.Join(dir, "real.md"), []byte("newer"), time.Time{}, 0o644); err != nil {
		t.Errorf("a file in a read-only folder: %v", err)
	}
}

func TestFileArgs(t *testing.T) {
	got := fileArgs([]string{"a.md", "/x/b.md", "-flag", "", "../c.md", "file:///x/%D0%B0%20b.md", "file://host/c.md"}, "/home/u")
	if strings.Join(got, "|") != "/home/u/a.md|/x/b.md|/home/c.md|/x/а b.md|/home/u/file:/host/c.md" {
		t.Errorf("got %v", got)
	}
}

func TestPrintPage(t *testing.T) {
	dir := folder(t, map[string]string{
		"my pic.svg": `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9"><rect width="9" height="9"/></svg>`, "secret.txt": "top secret",
	})
	job := printJob{
		title: "a <b>", dir: dir, look: options{Math: true, Mermaid: true}, remote: newRemoteImages(func(netip.Addr) bool { return true }),
		text: "# One\n\n# One\n\n![pic](my%20pic.svg) ![no](secret.txt) ![web](https://example.com/x.png)\n\n$x^2$ and $\\frac{a$\n\n$$y$$\n\n" +
			"```mermaid\nflowchart LR\n  A --> B\n```\n\n<script>evil()</script><a href=\"javascript:evil()\" onclick=\"evil()\">x</a>\n\n[up](#one-1)\n\n<iframe src=\"https://example.com\"></iframe>\n\n- [x] done\n",
	}
	page := job.page("NONCE")
	for _, want := range []string{
		"a &lt;b&gt;", `id="one"`, `id="one-1"`, `href="#one-1"`, "data:image/svg+xml;base64,", "[no]", "[web]", `class="formula"`, `class="formula display"`, `class="diagram"`, `\frac{a`, "checked",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q in the page", want)
		}
	}
	for _, bad := range []string{"<script>evil", "<iframe", "onclick", "javascript:", "top secret", `src="https:`} {
		if strings.Contains(page, bad) {
			t.Errorf("%q is in the page", bad)
		}
	}

	done := make(chan error, 1)
	addresses := make(chan string, 1)
	go func() {
		done <- servePage(job, func(address string) error { addresses <- address; return nil })
	}()
	address := <-addresses
	get := func(address string) (*http.Response, string) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		body, _ := io.ReadAll(res.Body)

		return res, string(body)
	}
	if res, body := get(address); res.StatusCode != http.StatusOK || !strings.Contains(body, "print()") || !strings.Contains(res.Header.Get("Content-Security-Policy"), "script-src 'nonce-") {
		t.Errorf("status %s, policy %q", res.Status, res.Header.Get("Content-Security-Policy"))
	}
	if res, _ := get(address[:strings.LastIndex(address, "/")] + "/"); res.StatusCode != http.StatusNotFound {
		t.Errorf("without the secret: %s", res.Status)
	}
	if path := os.Getenv("MDMAN_PICTURES"); path != "" {
		if err := os.WriteFile(filepath.Join(path, "print.html"), []byte(page), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestWindowPicture saves pictures of the whole window to the folder MDMAN_PICTURES.
func TestWindowPicture(t *testing.T) {
	dir := os.Getenv("MDMAN_PICTURES")
	if dir == "" {
		t.Skip("MDMAN_PICTURES is not set")
	}
	for name, set := range map[string]func(*app, *ui.Tester){
		"split-dark":    func(a *app, tt *ui.Tester) { tt.SetDark(true); a.settings.panel.Set(panelTOC) },
		"split-light":   func(a *app, _ *ui.Tester) { a.settings.panel.Set(panelTOC) },
		"settings-uk":   func(a *app, tt *ui.Tester) { tt.SetLocale("uk"); a.settings.panel.Set(panelSettings) },
		"settings-dark": func(a *app, tt *ui.Tester) { tt.SetDark(true); a.settings.panel.Set(panelSettings) },
		"recent":        func(a *app, _ *ui.Tester) { a.settings.panel.Set(panelRecent) },
		"mixed":         func(a *app, tt *ui.Tester) { tt.SetDark(true); a.settings.themePreview.Set(themeLight) },
		"help":          func(a *app, tt *ui.Tester) { tt.SetLocale("uk"); a.openHelp(helpShortcuts) },
		"help-about":    func(a *app, tt *ui.Tester) { tt.SetDark(true); a.openHelp(helpAbout) },
		"help-licenses": func(a *app, _ *ui.Tester) { a.openHelp(helpLicenses) },
		"help-overview": func(a *app, _ *ui.Tester) { a.openHelp(helpOverview) },
		"help-markdown": func(a *app, tt *ui.Tester) { tt.SetDark(true); a.openHelp(helpMarkdown) },
		"help-search":   func(a *app, tt *ui.Tester) { a.openHelp(helpOverview); tt.Advance(time.Second); tt.Type("link") },
		"many-tabs": func(a *app, tt *ui.Tester) {
			tt.SetLocale("uk")
			for range 9 {
				a.newFile()
				a.doc().path.Set("/notes/" + strings.Repeat("name ", len(a.docs.Peek())%4+1) + ".md")
			}
		},
		"preview": func(a *app, _ *ui.Tester) { a.settings.mode.Set(modePreview) },
		"find":    func(a *app, tt *ui.Tester) { tt.Key(ui.Cmd, ui.KeyH) },
		"find-preview": func(a *app, tt *ui.Tester) {
			a.settings.mode.Set(modePreview)
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Type("the")
		},
		"more-menu": func(_ *app, tt *ui.Tester) { _ = tt.Click("More options") },
		"table-new": func(a *app, tt *ui.Tester) { _ = tt.Click("Table"); tt.Advance(time.Second); tt.Type("Name") },
		"table": func(a *app, tt *ui.Tester) {
			tt.SetDark(true)
			pictureTable(a, tt)
			a.table.Peek().pick(spot{3, 1}, spot{4, 2})
			a.table.Peek().focus()
		},
		"table-uk": func(a *app, tt *ui.Tester) { tt.SetLocale("uk"); pictureTable(a, tt) },
		"table-menu": func(a *app, tt *ui.Tester) {
			tt.SetLocale("uk")
			pictureTable(a, tt)
			_ = tt.Click("Рядок")
		},
		"table-saved":    func(a *app, tt *ui.Tester) { pictureTable(a, tt); _ = tt.Click("Insert") },
		"nothing-opened": func(a *app, _ *ui.Tester) { a.settings.workspace.Set(""); a.newFile(); a.settings.panel.Set(panelTOC) },
	} {
		size := image.Pt(1280, 800)
		if name == "settings-uk" || name == "table-uk" || name == "many-tabs" {
			size = image.Pt(900, 600)
		}
		a := newApp("")
		tt := ui.NewTester(a.view, float32(size.X), float32(size.Y))
		tt.Frame()
		a.loadAll([]string{"testdata", "testdata/sample.md", "testdata/rich.md"})
		settle(t, a, tt)
		set(a, tt)
		tt.Advance(time.Second)
		settle(t, a, tt)
		time.Sleep(300 * time.Millisecond) // for the pictures and diagrams
		tt.Advance(time.Second)
		settle(t, a, tt)
		savePicture(t, tt, filepath.Join(dir, "window-"+name+".png"))
		tt.Close()
	}
}

// pictureTable opens the editor of tables on a table with merged cells.
func pictureTable(a *app, tt *ui.Tester) {
	a.newFile()
	a.openTable()
	e := a.table.Peek()
	e.change(func(area) {
		e.table.fill(0, 0, [][]string{
			{"Region", "Sales", "", "Note"}, {"", "2025", "2026", ""}, {"North", "120", "**140**", "`plan` met"},
			{"South", "80", "95", "A longer note that takes more than one line of the cell"}, {"West", "60", "$x^2$", "[report](https://example.com)"},
		})
		e.table.merge(area{0, 0, 2, 1})
		e.table.merge(area{0, 1, 1, 3})
		e.table.setHeaderColumn(true)
		e.table.setAlign(area{0, 1, 1, 3}, alignRight)
		e.anchor, e.head = spot{2, 0}, spot{2, 0}
	})
	tt.Advance(time.Second)
}
