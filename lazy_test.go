package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// The quick search of definitions finds what the expression finds in the whole text.
func TestDefinitionLines(t *testing.T) {
	parts := []string{"[a]:", "[^n]: x", " ", "\n", "x", "[", "]", "]: u", "\t", "^", "   ", "[b c]: http://q 't'", "\n\n", "\r\n"}
	rnd := rand.New(rand.NewPCG(1, 2))
	for range 50_000 {
		var b strings.Builder
		for range rnd.IntN(14) {
			b.WriteString(parts[rnd.IntN(len(parts))])
		}
		src := b.String()
		want := map[string]string{}
		for _, m := range linkDef.FindAllStringSubmatch(src, -1) {
			if label := parser.NormalizeLabel(m[1]); want[label] == "" {
				want[label] = m[0]
			}
		}
		if got := definitions(src); !maps.Equal(got, want) {
			t.Fatalf("%q: %q, want %q", src, got, want)
		}
		if got := hasFootnote(src); got != footnoteDef.MatchString(src) {
			t.Fatalf("%q: a footnote: %v", src, got)
		}
	}
}

func TestSlugsOfSameHeadings(t *testing.T) {
	p := parse("# a\n\n# a-1\n\n# a\n\n# a\n\n# a-1\n", extensions)
	var got []string
	for _, h := range p.headings {
		got = append(got, h.slug)
	}
	if want := "a a-1 a-2 a-3 a-1-1"; strings.Join(got, " ") != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// What nothing shows is not parsed, and is as soon as something does.
func TestParsesOnlyWhatShows(t *testing.T) {
	a, tt := openApp(t, "# One\n")
	a.settings.mode.Set(modeEditor)
	settle(t, a, tt)
	a.doc().editor.Select(0, 0)
	_ = tt.Focus("Document text")
	tt.Type("# New\n\n")
	settle(t, a, tt)
	if !a.doc().preview.late || a.hasBlock("# New") {
		t.Error("parsed for nobody")
	}
	a.settings.panel.Set(panelTOC)
	settle(t, a, tt)
	if toc := a.doc().preview.toc.Peek(); len(toc) != 2 || toc[0].text != "New" {
		t.Errorf("contents %+v", toc)
	}
	a.settings.panel.Set(panelNone)
	tt.Frame()
	a.doc().editor.Select(0, 0)
	_ = tt.Focus("Document text")
	tt.Type("first\n\n")
	a.settings.mode.Set(modePreview)
	settle(t, a, tt)
	if !a.hasBlock("first") || !has(tt, "first") {
		t.Errorf("the preview is old: %q", tt.Texts())
	}
}

func TestSessionParsesTheFrontTab(t *testing.T) {
	dir := folder(t, map[string]string{"a.md": "# A\n\n## End\n", "b.md": "# B\n"})
	a := newApp("")
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	tt.Frame()
	a.settings.session = session{Active: "1", Tabs: []sessionTab{{ID: "1", Path: filepath.Join(dir, "a.md")}, {ID: "2", Path: filepath.Join(dir, "b.md")}}}
	a.start(nil)
	settle(t, a, tt)
	if !a.hasBlock("# A") || !has(tt, "End") {
		t.Errorf("the tab in front does not show: %q", tt.Texts())
	}
	a.turn(1)
	if !a.doc().preview.late && !a.doc().preview.parsing {
		t.Error("the other tab was parsed")
	}
	settle(t, a, tt)
	if !a.hasBlock("# B") {
		t.Error("the other tab does not show")
	}
}

// Pictures of the web take no more memory than is given to them, and one let go
// comes back without the network.
func TestRemotePicturesInMemory(t *testing.T) {
	var file bytes.Buffer
	if err := png.Encode(&file, image.NewGray(image.Rect(0, 0, 2000, 1500))); err != nil { // 12 MB of pixels
		t.Fatal(err)
	}
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		_, _ = w.Write(file.Bytes())
	}))
	defer srv.Close()
	r := newRemoteImages(func(netip.Addr) bool { return true })
	load := func(n int) {
		if src, err := r.load(fmt.Sprintf("%s/%d.png", srv.URL, n)); err != nil || src == nil {
			t.Fatal(err)
		}
	}
	for n := range 15 {
		load(n)
		load(0) // in use all the time
	}
	pixels := 0
	for _, k := range r.kept {
		if k.src != nil {
			pixels += k.size
		}
	}
	if pixels > remotePixels || pixels < remotePixels/2 {
		t.Errorf("%d MB of pixels", pixels>>20)
	}
	if r.kept[srv.URL+"/0.png"].src == nil || r.kept[srv.URL+"/1.png"].src != nil {
		t.Error("not the oldest went")
	}
	load(1)
	if got := asked.Load(); got != 15 {
		t.Errorf("asked the network %d times", got)
	}
}
