package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/FanSoftLab/mdman/locales"
)

func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return dir
}

func (a *app) names() (out []string) {
	for _, d := range a.docs.Peek() {
		out = append(out, filepath.Base(d.path.Peek()))
	}

	return out
}

func TestLinksOpenInTabs(t *testing.T) {
	dir := folder(t, map[string]string{
		"README.md":     "[log](changelog.md) [top](docs/#install) [self](#x) [gone](none.md) [code](main.go)\n",
		"CHANGELOG.md":  "# Changes\n",
		"docs/index.md": synthDoc(20_000) + "\n\n## Install\n\n" + synthDoc(20_000) + "\n[up](/README.md)\n",
		"main.go":       "package main\n",
	})
	a, tt := openApp(t, "")
	a.load(filepath.Join(dir, "README.md"), "")
	settle(t, a, tt)
	if n := len(a.docs.Peek()); n != 1 {
		t.Fatalf("%d tabs: the empty document did not give its place", n)
	}

	if err := tt.Click("log"); err != nil {
		t.Fatal(err)
	}
	settle(t, a, tt)
	if got := a.doc().path.Peek(); filepath.Base(got) != "CHANGELOG.md" || len(a.docs.Peek()) != 2 {
		t.Fatalf("a click opened %q, tabs %q", got, a.names())
	}

	readme := a.docs.Peek()[0]
	a.follow(readme, "docs/#install")
	settle(t, a, tt)
	settle(t, a, tt)
	p := a.doc().preview
	if i, _, _ := p.top(); i != p.doc.anchors["install"] || i == 0 {
		t.Errorf("at block %d, want %d", i, p.doc.anchors["install"])
	}

	n := len(a.docs.Peek())
	a.follow(a.doc(), "/README.md")
	if a.doc() != readme || len(a.docs.Peek()) != n {
		t.Errorf("a file already open got another tab: %q", a.names())
	}
	a.follow(readme, "none.md")
	if len(a.docs.Peek()) != n {
		t.Error("a file that is not there got a tab")
	}
	a.follow(readme, "main.go")
	settle(t, a, tt)
	if a.doc().preview.shown() {
		t.Error("code has a preview")
	}
}

func TestLocalLink(t *testing.T) {
	for link, want := range map[string][3]string{
		"changelog.md": {"changelog.md", "", "y"}, "a%20b.md#c-d": {"a b.md", "c-d", "y"}, "../x/": {"../x/", "", "y"},
		"file:///tmp/a.md": {"/tmp/a.md", "", "y"}, "100%.md": {"100%.md", "", "y"},
		"https://a/b.md": {}, "mailto:a@b": {}, "#x": {}, "javascript:x": {}, "//host/a": {}, "": {},
	} {
		path, anchor, ok := localLink(link)
		if path != want[0] || anchor != want[1] || ok != (want[2] != "") {
			t.Errorf("%q: %q %q %v", link, path, anchor, ok)
		}
	}
}

func TestTabs(t *testing.T) {
	a, tt := openApp(t, "one")
	first := a.doc()
	a.newFile()
	second := a.doc()
	if first == second || a.add() != second {
		t.Fatal("a new document must get a tab, and an unused one keep it")
	}
	tt.Frame()

	// Each tab has its own text.
	if err := tt.Focus("Document text"); err != nil {
		t.Fatal(err)
	}
	tt.Type("two")
	settle(t, a, tt)
	if first.editor.Buffer.Snapshot().String() != "one" || second.editor.Buffer.Snapshot().String() != "two" {
		t.Error("typing went to another tab")
	}

	tt.Key(ui.Ctrl, ui.KeyTab)
	settle(t, a, tt)
	if a.doc() != first || !has(tt, "one") {
		t.Error("Ctrl+Tab did not turn to the other tab")
	}

	a.remove(first)
	a.remove(first)
	settle(t, a, tt)
	if a.doc() != second {
		t.Error("the tab left is not in front")
	}
	a.remove(second)
	settle(t, a, tt)
	if len(a.docs.Peek()) != 1 || !a.doc().unused() {
		t.Error("closing the last tab must leave a new document")
	}
}

func TestSettingsPanel(t *testing.T) {
	a, tt := openApp(t, "# One\n")
	a.load("testdata/rich.md", "")
	settle(t, a, tt)
	time.Sleep(100 * time.Millisecond)
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Load images from the internet"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.settings.remote.Peek() {
		t.Error("the switch does nothing")
	}
	if dir := os.Getenv("MDMAN_PICTURES"); dir != "" {
		savePicture(t, tt, filepath.Join(dir, "settings.png"))
	}
}

func TestTabKeepsPlace(t *testing.T) {
	a, tt := openApp(t, synthDoc(60_000))
	d := a.doc()
	d.editor.SetScrollY(d.editor.LineTop(500))
	for range 10 {
		tt.Frame()
	}
	at, _, _ := d.preview.top()
	a.newFile()
	settle(t, a, tt)
	a.turn(1)
	settle(t, a, tt)
	settle(t, a, tt)
	if got, _, _ := d.preview.top(); at == 0 || got < at-1 || got > at+1 {
		t.Errorf("came back at block %d, was at %d", got, at)
	}
}

func TestSettings(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "conf")
	a := newApp(dir)
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(time.Second)
	if _, err := os.Stat(filepath.Join(dir, "settings.json")); err == nil {
		t.Error("written before any change")
	}
	a.doc().show("", "$x^2$\n\n```mermaid\nflowchart LR\n  A --> B\n```\n", time.Time{}, "")
	settle(t, a, tt)
	time.Sleep(50 * time.Millisecond)
	settle(t, a, tt)
	if _, ok := tt.Find("Mermaid diagram"); !ok || has(tt, "$x^2$") {
		t.Fatalf("not drawn: %q", tt.Texts())
	}

	a.settings.math.Set(false)
	a.settings.mermaid.Set(false)
	settle(t, a, tt)
	settle(t, a, tt)
	if _, ok := tt.Find("Mermaid diagram"); ok || !has(tt, "$x^2$") {
		t.Errorf("still drawn: %q", tt.Texts())
	}
	tt.Advance(time.Second)
	if got := newSettings(filepath.Join(dir, "settings.json")).look(); got != (options{Wrap: true, RemoteImages: true}) {
		t.Errorf("kept %+v", got)
	}
}

func TestRemoteImages(t *testing.T) {
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.URL.Path != "/a.svg" {
			_, _ = w.Write([]byte("not a picture"))
			return
		}
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><rect width="20" height="10"/></svg>`))
	}))
	defer srv.Close()

	if _, err := newRemoteImages(isPublic).load(srv.URL + "/a.svg"); !errors.Is(err, errPrivate) || asked.Load() != 0 {
		t.Errorf("a local service was asked: %v", err)
	}
	for ip, want := range map[string]bool{"8.8.8.8": true, "127.0.0.1": false, "192.168.1.1": false, "169.254.1.1": false, "::1": false, "fd00::1": false} {
		if isPublic(netip.MustParseAddr(ip)) != want {
			t.Errorf("%s: not %v", ip, want)
		}
	}

	a, tt := openApp(t, "")
	a.settings.remote.Set(false)
	tt.Frame()
	a.remote = newRemoteImages(func(netip.Addr) bool { return true })
	a.doc().preview.remote = a.remote
	a.doc().show("", "![one]("+srv.URL+"/a.svg)\n\n<img src=\""+srv.URL+"/a.svg\" alt=\"two\">\n\n![three]("+srv.URL+"/b.svg)\n", time.Time{}, "")
	settle(t, a, tt)
	time.Sleep(50 * time.Millisecond)
	if asked.Load() != 0 {
		t.Fatal("asked while turned off")
	}

	a.settings.remote.Set(true)
	settle(t, a, tt)
	time.Sleep(200 * time.Millisecond)
	settle(t, a, tt)
	if asked.Load() == 0 || has(tt, "[two]") || !has(tt, "three") {
		t.Errorf("asked %d times, shows %q", asked.Load(), tt.Texts())
	}
}

func TestAllTabsMenu(t *testing.T) {
	a := newApp("")
	tt := ui.NewTester(a.view, 900, 600)
	defer tt.Close()
	tt.Frame()
	for _, name := range []string{"a", "b", "c", "d"} {
		a.newFile()
		a.doc().path.Set("/notes/" + name + ".md")
	}
	tt.Advance(time.Second)
	first := a.docs.Peek()[0]
	if err := tt.Click("All tabs"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if a.doc() != first {
		t.Errorf("in front: %s", a.doc().path.Peek())
	}
}

// The status bar follows the document although the editor is not on the screen.
func TestLineCountInPreview(t *testing.T) {
	dir := folder(t, map[string]string{"a.md": "1\n2\n3"})
	a := newApp("")
	a.settings.mode.Set(modePreview)
	tt := ui.NewTester(a.view, 900, 600)
	defer tt.Close()
	tt.Frame()
	a.start([]string{filepath.Join(dir, "a.md")})
	settle(t, a, tt)
	if !slices.Contains(tt.Texts(), locales.StatusLines(3)) {
		t.Errorf("texts %q", tt.Texts())
	}
}
