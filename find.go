package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// finder searches the preview. The editor has a find bar of its own.
type finder struct {
	open  *ui.Signal[bool]
	query *ui.Signal[string]
	match *ui.Signal[int]
	focus func()
}

func newFinder() finder {
	return finder{open: ui.NewSignal(false), query: ui.NewSignal(""), match: ui.NewSignal(0)}
}

// place is a match: the n-th one of a block.
type place struct{ block, n int }

// mark is the current match, by the id of its block.
type mark struct {
	id uint64
	n  int
}

// search opens the find bar of the side that shows. cmd is editor.Find or
// editor.FindReplace.
func (a *app) search(cmd editor.Command) {
	if ui.Untrack(a.editing) {
		a.doc().focus()
		a.doc().editor.Run(cmd)

		return
	}
	a.find.open.Set(true)
	if a.find.focus != nil {
		a.find.focus()
	}
}

// bar makes the find bar of the preview.
func (f *finder) bar(a *app) {
	places := ui.NewMemoFunc(func() []place {
		if !f.open.Get() || a.editing() {
			return nil
		}

		return a.current.Get().preview.matches(f.query.Get())
	}, nil)
	bar := ui.FindBar(f.open, f.query, func() int { return len(places.Get()) }, f.match)
	f.focus = func() { bar.Focus() }

	ui.Watch(a.editing, func(on, _ bool) {
		if on {
			f.open.Set(false)
		}
	})
	type state struct {
		at    place
		found bool
	}
	ui.Watch(func() state {
		all, i := places.Get(), f.match.Get()
		if i < 0 || i >= len(all) {
			return state{}
		}

		return state{all[i], true}
	}, func(now, _ state) {
		p := a.doc().preview
		if !now.found {
			p.marked.Set(mark{})
			return
		}
		blocks := p.blocks.Peek()
		if now.at.block < len(blocks) {
			p.marked.Set(mark{blocks[now.at.block].id, now.at.n})
			a.doc().leader = panePreview
			p.place(a.ctx, now.at.block, 0, 3)
		}
	})
	ui.Watch(func() string {
		if !f.open.Get() {
			return ""
		}

		return strings.TrimSpace(f.query.Get())
	}, func(query, _ string) { a.doc().preview.query.Set(query) })
}

// matches returns where query is in the words of the document.
func (p *preview) matches(query string) (out []place) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	for i, b := range p.blocks.Get() {
		text := b.text.Get()
		if b.plainOf != text {
			b.plain, b.plainOf = strings.ToLower(words(text)), text
		}
		for n := range strings.Count(b.plain, query) {
			out = append(out, place{i, n})
		}
	}

	return out
}

// words returns the text of Markdown as the preview shows it.
func words(text string) string {
	d := parser.New(extensions)
	d.Set(text)
	var b strings.Builder
	var walk func(i int)
	walk = func(i int) {
		switch d.Block(i).Kind {
		case parser.CodeBlock, parser.HTMLBlock:
			for k := range d.LineCount(i) {
				text, _ := d.Line(i, k)
				b.WriteString(text)
				b.WriteByte('\n')
			}
		default:
			if in := d.Inlines(i); in != nil {
				b.WriteString(parser.PlainText(in))
				b.WriteByte('\n')
			}
		}
		for kid := range d.Children(i) {
			walk(kid)
		}
	}
	walk(0)

	return b.String()
}
