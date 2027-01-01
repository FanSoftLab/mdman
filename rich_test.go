package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/caelyreth/untie"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// show opens text and waits for what is drawn on goroutines.
func show(t *testing.T, text string) (*app, *ui.Tester) {
	t.Helper()
	a, tt := openApp(t, text)
	time.Sleep(50 * time.Millisecond)
	settle(t, a, tt)

	return a, tt
}

func has(tt *ui.Tester, text string) bool {
	return slices.ContainsFunc(tt.Texts(), func(shown string) bool { return strings.Contains(shown, text) })
}

func TestHTMLStaysTogether(t *testing.T) {
	for src, want := range map[string]int{
		"<div>\n\n# a\n\nb\n\n</div>\n\nc":                                                2,
		"<details>\n<summary>s</summary>\n\n<div>\n\na\n\n</div>\n\nb\n\n</details>\n\nc": 2,
		"<p>\n\na\n\nb":                  3, // never closed
		"<div>\n<p>\n\na\n\n</div>\n\nb": 2, // </div> closes <p>
		"</div>\n\na":                    2,
		"<br>\n\na":                      2,
	} {
		if p := parse(src, extensions); len(p.texts) != want {
			t.Errorf("%q: blocks %q, want %d", src, p.texts, want)
		}
	}
	if p := parse("a\n\n<div>\n\n# Head\n\n<a name=\"Mark\"></a>\n\n</div>", extensions); p.anchors["head"] != 1 || p.anchors["mark"] != 1 {
		t.Errorf("anchors %v", p.anchors)
	}
}

func TestHTMLIsDrawn(t *testing.T) {
	_, tt := show(t, "<div align=\"center\">\n\n**bold** [site][s]\n\n</div>\n\n<table><tr><td>cell</td></tr></table>\n\nx <a href=\"https://example.com\">anchor</a>\n\n<script>evil()</script>\n\n<file path=\"x\">\ndata\n</file>\n\n[s]: https://example.com\n")
	for _, want := range []string{"bold", "site", "cell", "anchor", "<script>evil()", "<file path"} {
		if !has(tt, want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	for _, bad := range []string{"<div", "<td", "<a href", "**"} {
		if has(tt, bad) {
			t.Errorf("%q shows as text", bad)
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// What is open stays open when the text around it changes.
func TestDetailsKeepState(t *testing.T) {
	a, tt := show(t, "<details>\n<summary>Read on</summary>\n\nhidden text\n\n</details>\n\nend")
	if has(tt, "hidden text") {
		t.Fatal("open from the start")
	}
	if err := tt.Click("Read on"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !has(tt, "hidden text") {
		t.Fatalf("a click did not open it: %q", tt.Texts())
	}
	n := strings.Index(a.doc().editor.Buffer.Snapshot().String(), " text")
	a.doc().editor.Select(n, n)
	_ = tt.Focus("Document text")
	tt.Type("!")
	settle(t, a, tt)
	if !has(tt, "hidden! text") {
		t.Errorf("typing inside closed it: %q", tt.Texts())
	}
}

func TestMath(t *testing.T) {
	for _, tex := range []string{`a^2`, `\frac{a}{b}`, `\text{інакше}`, `\begin{pmatrix}a&b\\c&d\end{pmatrix}`} {
		if layoutMath(tex, untie.Display, 16) == nil {
			t.Errorf("%s is not drawn", tex)
		}
	}
	for _, tex := range []string{`\frac{a`, `\nosuch`} {
		if layoutMath(tex, untie.Inline, 16) != nil {
			t.Errorf("%s has a mistake, and is drawn", tex)
		}
	}
	src := `\begin{cases}a&\begin{pmatrix}1&2\end{pmatrix}\\b\&&c\end{cases}`
	want := `\begin{cases}a&\quad \begin{pmatrix}1&2\end{pmatrix}\\b\&&\quad c\end{cases}`
	if got := spaceCases(src); got != want {
		t.Errorf("got %s", got)
	}
}

func TestMermaid(t *testing.T) {
	a, tt := show(t, "```mermaid\nflowchart LR\n  A --> B\n```\n\n```mermaid\nflowchart LR\n  A -->\n```\n\n```mermaid\nnosuch\n```\n")
	if _, ok := tt.Find("Mermaid diagram"); !ok {
		t.Errorf("no diagram: %q", tt.Texts())
	}
	if !has(tt, "Error in the diagram") {
		t.Errorf("no error: %q", tt.Texts())
	}
	if err := tt.Click("Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if r, ok := tt.Find("Large diagram"); !ok || r.W < 300 {
		t.Errorf("a click did not show it large: %v", r)
	}
	large := func() *ui.Bitmap {
		for _, sig := range a.doc().preview.diagrams.kept {
			if d := sig.Peek(); d.svg != nil && d.large != nil {
				return d.large.pixels
			}
		}

		return nil
	}
	for i := 0; large() == nil && i < 200; i++ {
		time.Sleep(20 * time.Millisecond)
		tt.Frame()
	}
	if large() == nil {
		t.Error("the large one was never drawn")
	}
	tt.Frame()
	if path := os.Getenv("MDMAN_PICTURES"); path != "" {
		savePicture(t, tt, filepath.Join(path, "large.png"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Large diagram"); ok {
		t.Error("Escape did not close it")
	}
	if large() != nil {
		t.Error("the pixels of the large one stay")
	}
	if d, err := drawDiagram(diagramKey{code: strings.Repeat("x", maxDiagram+1)}); d != nil || err == nil {
		t.Error("a diagram too big was drawn")
	}
}

func TestBrokenPicture(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.svg", "a.png", "a.webp"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("not a picture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "a.md")
	text := "![one](a.svg)\n\n![two](a.png)\n\n![three](a.webp)\n\n<img src=\"a.svg\" alt=\"four\">\n\n![five](none.png)\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	a, tt := openApp(t, "")
	a.load(path, "")
	settle(t, a, tt)
	time.Sleep(50 * time.Millisecond)
	settle(t, a, tt)
	for _, want := range []string{"one", "two", "three", "four", "five"} {
		if !has(tt, want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
}

func TestPicturesFit(t *testing.T) {
	for _, c := range []struct{ w, h, share, room, wantW, wantH float32 }{
		{100, 50, 0, 400, 100, 50}, {800, 400, 0, 400, 400, 200}, {100, 50, 0.5, 400, 200, 100},
	} {
		var el ui.Element
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() { el = fitted(c.w, c.h, c.share, func(*ui.Painter, ui.Rect) {}) })
		}, c.room, 600)
		tt.Frame()
		if b := el.Bounds(); b.W != c.wantW || b.H != c.wantH {
			t.Errorf("%+v: %v by %v", c, b.W, b.H)
		}
		tt.Close()
	}
}

// TestFiles opens each file named in MDMAN_FILES, one on a line, and scrolls
// through it.
func TestFiles(t *testing.T) {
	list, err := os.ReadFile(os.Getenv("MDMAN_FILES"))
	if err != nil {
		t.Skip("MDMAN_FILES is not set")
	}
	a, tt := openApp(t, "")
	a.settings.mode.Set(modePreview)
	for _, path := range strings.Fields(string(list)) {
		t0 := time.Now()
		a.load(path, "")
		settle(t, a, tt)
		opened := time.Since(t0)
		var worst time.Duration
		for range 60 {
			t0 := time.Now()
			a.doc().preview.list.ScrollBy(500)
			tt.Frame()
			worst = max(worst, time.Since(t0))
		}
		if opened > 500*time.Millisecond || worst > 30*time.Millisecond {
			t.Logf("%s: open %v, worst frame %v", path, opened, worst)
		}
	}
}
