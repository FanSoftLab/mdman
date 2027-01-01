package main

import (
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func openApp(t *testing.T, text string) (*app, *ui.Tester) {
	t.Helper()
	a := newApp("")
	tt := ui.NewTester(a.view, 1200, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	a.doc().show("", text, time.Time{}, "")
	settle(t, a, tt)

	return a, tt
}

// blockAt returns the block that line is in.
func (a *app) blockAt(line int) int {
	return max(sort.SearchInts(a.doc().preview.doc.starts, line+1)-1, 0)
}

func (a *app) hasBlock(text string) bool {
	return slices.ContainsFunc(a.doc().preview.blocks.Peek(), func(b *block) bool { return b.text.Peek() == text })
}

func TestTypingShowsInPreview(t *testing.T) {
	a, tt := openApp(t, "# Title\n\nfirst\n")
	if err := tt.Focus("Document text"); err != nil {
		t.Fatal(err)
	}
	a.doc().editor.Select(a.doc().editor.Buffer.Snapshot().Len(), a.doc().editor.Buffer.Snapshot().Len())
	tt.Type("\nПривіт **світ**")
	settle(t, a, tt)
	if !a.hasBlock("Привіт **світ**") || !strings.HasSuffix(a.doc().title(), "•") {
		t.Errorf("blocks %d, title %q, texts %q", len(a.doc().preview.blocks.Peek()), a.doc().title(), tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSyncScroll(t *testing.T) {
	a, tt := openApp(t, synthDoc(100_000))

	// The editor leads.
	for _, line := range []int{400, 40, 900} {
		a.doc().leader = paneEditor
		a.doc().editor.SetScrollY(a.doc().editor.LineTop(line))
		for range 10 {
			tt.Frame()
		}
		first, _ := a.doc().editor.VisibleLines()
		want := a.blockAt(first)
		if got, _, ok := a.doc().preview.top(); !ok || got < want-1 || got > want+1 {
			t.Errorf("editor at line %d: preview at block %d (%v), want %d", first, got, ok, want)
		}
	}

	// The preview leads, by the wheel.
	r, ok := tt.Find("Document preview")
	if !ok {
		t.Fatal("no preview")
	}
	at := ui.Point{X: a.doc().preview.list.Bounds().X + 100, Y: r.Y + 300}
	for range 20 {
		tt.Wheel(at, 0, 300, true, 0)
		tt.Frame()
	}
	for range 10 {
		tt.Frame()
	}
	i, _, _ := a.doc().preview.top()
	first, _ := a.doc().editor.VisibleLines()
	got := a.blockAt(first)
	if a.doc().leader != panePreview || got < i-1 || got > i+1 {
		t.Errorf("preview at block %d, editor at block %d", i, got)
	}
}

func TestAnchorsAndModes(t *testing.T) {
	a, tt := openApp(t, synthDoc(50_000))
	a.doc().leader = panePreview
	if !a.doc().preview.openLink("#section-60") {
		t.Error("the link was not taken")
	}
	tt.Advance(2 * time.Second)
	if i, _, _ := a.doc().preview.top(); i != a.doc().preview.doc.anchors["section-60"] {
		t.Errorf("at block %d, want %d", i, a.doc().preview.doc.anchors["section-60"])
	}
	if a.doc().preview.openLink("https://example.com") {
		t.Error("a web link must go to the browser")
	}
	for _, m := range []int{modeEditor, modePreview, modeBoth} {
		a.settings.mode.Set(m)
		settle(t, a, tt)
	}
	if !a.doc().preview.shown() {
		t.Error("the preview did not come back")
	}
}

func TestSaveKeepsBytes(t *testing.T) {
	for name, text := range map[string]string{
		"crlf": "# a\r\n\r\nb\r\n", "mixed": "a\r\nb\nc", "bom": "\ufeff# a\n", "no end": "a", "empty": "", "blank": "\n\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "a.md")
			if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			a, _ := openApp(t, "")
			a.load(path, "")
			a.save(a.doc(), false, nil)
			got, err := os.ReadFile(path)
			if err != nil || string(got) != text {
				t.Errorf("%q became %q (%v)", text, got, err)
			}
			if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
				t.Errorf("mode %v", info.Mode())
			}
		})
	}
}

func TestWriteTextSeesOtherPrograms(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.md")
	mtime, err := writeFile(path, []byte("one"), time.Time{}, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, time.Time{}, mtime.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := writeFile(path, []byte("two"), mtime, 0o644); !errors.Is(err, errChanged) {
		t.Errorf("got %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "one" {
		t.Errorf("the file was replaced: %q", got)
	}
}

// TestSpeed prints how long the usual actions take: go test -run Speed -v
func TestSpeed(t *testing.T) {
	if !testing.Verbose() {
		t.Skip("prints timings; run with -v")
	}
	for _, size := range []int{100_000, 1_000_000} {
		text := synthDoc(size)
		t0 := time.Now()
		a, tt := openApp(t, text)
		open := time.Since(t0)

		typing := func(at int) (frame, shown time.Duration) {
			_ = tt.Focus("Document text")
			a.doc().editor.Select(at, at)
			settle(t, a, tt)
			before := a.doc().editor.Buffer.Snapshot().Version()
			t0 := time.Now()
			tt.Type("x")
			tt.Frame()
			frame = time.Since(t0)
			if a.doc().editor.Buffer.Snapshot().Version() == before {
				t.Fatal("nothing was typed")
			}
			settle(t, a, tt)

			return frame, time.Since(t0)
		}
		typing(30)
		f1, s1 := typing(30)
		f2, s2 := typing(a.doc().editor.Buffer.Snapshot().Len() - 2)

		a.doc().leader = paneEditor
		a.doc().editor.SetScrollY(0)
		tt.Frame()
		var worst, sum time.Duration
		for range 100 {
			t0 := time.Now()
			a.doc().editor.SetScrollY(a.doc().editor.ScrollY() + 60)
			tt.Frame()
			d := time.Since(t0)
			sum += d
			worst = max(worst, d)
		}
		t.Logf("%d KB: open %v; key at top: frame %v, in preview %v; key at end: frame %v, in preview %v; synced scroll frame %v, worst %v; parse %v",
			size/1000, open, f1, s1, f2, s2, sum/100, worst, a.doc().preview.took)
	}
}

// TestPicture saves pictures of the documents in testdata to the folder
// MDMAN_PICTURES.
func TestPicture(t *testing.T) {
	dir := os.Getenv("MDMAN_PICTURES")
	if dir == "" {
		t.Skip("MDMAN_PICTURES is not set")
	}
	for _, name := range []string{"sample", "rich"} {
		for _, dark := range []bool{false, true} {
			a := newApp("")
			a.settings.mode.Set(modePreview)
			tt := ui.NewTester(a.view, 900, 1500)
			tt.SetDark(dark)
			tt.Frame()
			a.load("testdata/"+name+".md", "")
			settle(t, a, tt)
			time.Sleep(500 * time.Millisecond) // for the pictures and diagrams
			settle(t, a, tt)

			savePicture(t, tt, filepath.Join(dir, fmt.Sprintf("%s-%v.png", name, dark)))
			tt.Close()
		}
	}
}

func savePicture(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(png.Encode(f, tt.Image()), f.Close()); err != nil {
		t.Fatal(err)
	}
}
