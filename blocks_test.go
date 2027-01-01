package main

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestParseCutsAtBlocks(t *testing.T) {
	src := "\n# One\n\ntext\nmore\n\n    code\n\n- a\n\n  b\n- c\n\n```\n# not a heading\n\nx\n```\n## One\n"
	p := parse(src, extensions)
	want := []string{"\n# One", "text\nmore", "    code", "- a\n\n  b\n- c", "```\n# not a heading\n\nx\n```", "## One"}
	if !slices.Equal(p.texts, want) {
		t.Errorf("blocks %q", p.texts)
	}
	if want := []int{0, 3, 6, 8, 13, 18}; !slices.Equal(p.starts, want) {
		t.Errorf("starts %v, want %v", p.starts, want)
	}
	if p.anchors["one"] != 0 || p.anchors["one-1"] != 5 {
		t.Errorf("anchors %v", p.anchors)
	}
}

func TestParseLinkDefinitions(t *testing.T) {
	p := parse("See [the docs][d] and [D].\n\nnone\n\n[d]: https://example.com\n", extensions)
	if len(p.texts) != 2 || !strings.HasSuffix(p.texts[0], "\n\n[d]: https://example.com") || strings.Contains(p.texts[0][:20], "https") {
		t.Errorf("blocks %q", p.texts)
	}
}

func TestParseFootnotesStayTogether(t *testing.T) {
	if p := parse("a[^1]\n\nb\n\n[^1]: note\n", extensions); len(p.texts) != 1 {
		t.Errorf("blocks %q", p.texts)
	}
}

func TestParseEmpty(t *testing.T) {
	for _, src := range []string{"", "\n\n", "[a]: https://example.com"} {
		parse(src, extensions)
	}
}

func TestReconcileKeepsRows(t *testing.T) {
	var id uint64
	old := reconcile(nil, []string{"a", "b", "c", "d"}, &id)

	edited := reconcile(old, []string{"a", "b2", "c", "d"}, &id)
	if !slices.Equal(edited, old) || edited[1].text.Peek() != "b2" {
		t.Error("an edit in a block replaced its row")
	}

	split := reconcile(edited, []string{"a", "b2", "new", "c", "d"}, &id)
	if len(split) != 5 || split[0] != old[0] || split[3] != old[2] || split[4] != old[3] {
		t.Error("a new block replaced the rows around it")
	}
}

// Whatever the edits, the blocks show the text, each under an id of its own.
func TestReconcileRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var id uint64
	var blocks []*block
	for range 3000 {
		texts := make([]string, r.IntN(8))
		for i := range texts {
			texts[i] = string(rune('a' + r.IntN(4)))
		}
		blocks = reconcile(blocks, texts, &id)
		seen := map[uint64]bool{}
		for i, b := range blocks {
			if b.text.Peek() != texts[i] || seen[b.id] {
				t.Fatalf("block %d of %q: %q, id %d", i, texts, b.text.Peek(), b.id)
			}
			seen[b.id] = true
		}
		if len(blocks) != len(texts) {
			t.Fatalf("%d blocks for %q", len(blocks), texts)
		}
	}
}

func TestLongListIsCut(t *testing.T) {
	list := func(mark func(i int) string, sep string) string {
		var b strings.Builder
		for i := range 400 {
			b.WriteString(mark(i) + "item with some words\n    - nested\n" + sep)
		}

		return b.String()
	}
	for name, c := range map[string]struct {
		src string
		cut bool
		pad float32
	}{
		"bullets": {list(func(int) string { return "- " }, ""), true, tightPad},
		"loose":   {list(func(int) string { return "- " }, "\n"), true, loosePad},
		"numbers": {list(func(i int) string { return strconv.Itoa(i+3) + ". " }, ""), true, tightPad},
		"ones":    {list(func(int) string { return "1. " }, ""), false, blockPad},
	} {
		p := parse("before\n\n"+c.src+"\nafter\n", extensions)
		if cut := len(p.texts) > 3; cut != c.cut {
			t.Errorf("%s: %d blocks", name, len(p.texts))
			continue
		}
		if p.pads[1].bottom != c.pad || p.pads[1].top != blockPad || p.pads[len(p.pads)-2].bottom != blockPad {
			t.Errorf("%s: pads %v", name, p.pads)
		}

		// The pieces have the same items and stay on their lines.
		items, lines := 0, strings.Split("before\n\n"+c.src, "\n")
		for i, text := range p.texts[1 : len(p.texts)-1] {
			d := parser.New(extensions)
			d.Set(text)
			for list := range d.Children(0) {
				if d.Block(list).Kind != parser.List {
					t.Fatalf("%s: a piece is %v", name, d.Block(list).Kind)
				}
				for range d.Children(list) {
					items++
				}
			}
			if first, _, _ := strings.Cut(text, "\n"); lines[p.starts[i+1]] != first {
				t.Fatalf("%s: piece %d is not on line %d", name, i, p.starts[i+1])
			}
		}
		if items != 400 {
			t.Errorf("%s: %d items", name, items)
		}
	}
}

// settle runs frames until the text typed is parsed and shown.
func settle(t *testing.T, a *app, tt *ui.Tester) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for tt.Frame(); a.doc().preview.parsing; tt.Frame() {
		if time.Now().After(deadline) {
			t.Fatal("the preview never caught up")
		}
		time.Sleep(time.Millisecond)
	}
	for range 5 {
		tt.Frame()
	}
}
