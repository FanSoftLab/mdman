package main

import (
	"net/url"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/FanSoftLab/mdman/locales"
)

// preview shows a Markdown document as a list of its blocks, parsed on a
// goroutine of its own.
type preview struct {
	blocks *ui.Signal[[]*block]
	took   time.Duration // parsing time of the text shown
	toc    *ui.Signal[[]heading]
	opts   *markdown.Options
	plain  *markdown.Options // shows HTML as it is written

	remake *ui.Signal[int] // makes the rows anew, with other options
	remote *remoteImages
	anchor string // of the heading to go to once parsed
	// openFile opens the file that a link leads to.
	openFile func(link string)

	math     formulas
	diagrams diagrams
	pictures pictures

	doc    parsed // of the blocks shown
	nextID uint64

	// One parse at a time. The text typed meanwhile waits here, only the
	// newest version of it.
	parsing bool
	next    *editor.Snapshot
	gen     int // goes up with each document opened
	// needed reports whether anything shows the blocks or the headings. Without it
	// the text is not parsed, and late says that it has changed since.
	needed  func() bool
	late    bool
	applied func()

	scroll *ui.ScrollState
	list   *ui.ListElement[*block, uint64]
	rows   map[uint64]ui.Element // the rows made at the moment

	query  *ui.Signal[string] // searched for
	marked *ui.Signal[mark]   // the match in front
}

func newPreview(remote *remoteImages) *preview {
	return &preview{
		blocks: ui.NewSignalFunc[[]*block](nil, slices.Equal),
		toc:    ui.NewSignalFunc[[]heading](nil, slices.Equal),
		query:  ui.NewSignal(""),
		marked: ui.NewSignal(mark{}),
		remake: ui.NewSignal(0),
		scroll: ui.NewScrollState(),
		rows:   map[uint64]ui.Element{},
		remote: remote,
	}
}

// configure sets how the document looks and its folder, where its images are.
func (p *preview) configure(dir string, set options) {
	o := &markdown.Options{Theme: linkTheme, Extensions: extensions, ShareSelection: true, OnLink: p.openLink, Code: map[string]func(*markdown.CodeBlockView){}}
	if set.Math {
		o.Math = p.math.display
		o.InlineMath = p.math.inline
		o.Code["math"] = func(b *markdown.CodeBlockView) { ui.Dynamic(func() { p.math.display(b.Code()) }) }
	} else {
		o.Extensions = noMath
	}
	if set.Mermaid {
		o.Code["mermaid"] = p.diagrams.view
	}
	o.EnableFrontmatter()
	o.LoadImage = p.loader(dir, set.RemoteImages)
	o.HTML = func(text string) { p.html(text, newState) }
	o.Block = p.paragraph

	p.pictures = pictures{load: o.LoadImage}
	p.opts = o
	p.plain = &markdown.Options{Theme: linkTheme, Extensions: o.Extensions, ShareSelection: true}
	p.remake.Set(p.remake.Peek() + 1)
}

func (p *preview) loader(dir string, remote bool) func(string) (ui.ImageSource, error) {
	var files func(string) (ui.ImageSource, error)
	if dir != "" {
		files = fileImages(dir)
	}

	return func(address string) (ui.ImageSource, error) {
		switch {
		case isRemote(address) && remote:
			return p.remote.load(address)
		case isNetworkPath(unescaped(address)):
			return nil, errNetworkPath
		case files != nil:
			return files(address)
		}

		return nil, errNotPicture
	}
}

func unescaped(address string) string {
	if plain, err := url.PathUnescape(address); err == nil {
		return plain
	}

	return address
}

// open shows another document.
func (p *preview) open(c *ui.Context, text editor.Snapshot) {
	p.gen++
	p.anchor = ""
	p.doc = parsed{}
	p.blocks.Set(nil)
	p.scroll.ScrollTo(0, 0)
	p.update(c, text)
}

// update shows text as soon as it is parsed.
func (p *preview) update(c *ui.Context, text editor.Snapshot) {
	if p.late = p.needed != nil && !p.needed(); p.late {
		p.next = nil
		return
	}
	if p.parsing {
		p.next = &text
		return
	}
	p.parsing = true
	gen, ext := p.gen, p.opts.Extensions

	go func() {
		t0 := time.Now()
		doc := parse(text.String(), ext)
		took := time.Since(t0)

		c.Post(func() {
			p.parsing = false
			if gen == p.gen {
				p.doc = doc
				blocks := reconcile(p.blocks.Peek(), doc.texts, &p.nextID)
				for i, b := range blocks {
					b.pad.Set(doc.pads[i])
				}
				p.blocks.Set(blocks)
				p.toc.Set(doc.headings)
				p.took = took
				if p.applied != nil {
					p.applied()
				}
				if anchor := p.anchor; anchor != "" {
					p.anchor = ""
					p.goTo(c, anchor)
				}
			}
			if next := p.next; next != nil {
				p.next = nil
				p.update(c, *next)
			}
		})
	}()
}

var (
	previewStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
	rowStyle     = s.Of(s.Width(s.Fill), s.Padding(0, 24), s.Align(s.Center))
	rowText      = s.Of(s.Width(s.Fill), s.MaxWidth(860)) // longer lines are hard to read
)

func (p *preview) view() {
	clear(p.rows)
	p.list = ui.List(p.blocks, func(b *block) uint64 { return b.id }, func(b *block, _ ui.ListRow) {
		row := ui.Column().Style(rowStyle, s.Dynamic(func() s.Attr {
			room := b.pad.Get()

			return s.Of(s.PaddingTop(room.top), s.PaddingBottom(room.bottom))
		})).Children(func() {
			html := ui.NewMemo(func() bool { return startsWithHTML(b.text.Get()) })
			ui.Column().Style(rowText).Children(func() {
				ui.Dynamic(func() {
					p.remake.Get()
					if html.Get() {
						p.html(b.text.Get(), b.opened)
					} else {
						markdown.View(b.text, p.opts)
					}
				})
			})
		})
		row.HighlightText(&ui.TextHighlight{
			Terms: func() []string { return []string{p.query.Get()} },
			Current: func() int {
				if m := p.marked.Get(); m.id == b.id {
					return m.n
				}

				return -1
			},
		})
		p.rows[b.id] = row
		ui.OnCleanup(func() {
			if p.rows[b.id] == row {
				delete(p.rows, b.id)
			}
		})
	}).EstimatedRowHeight(60).Label(locales.DocumentPreview()).Style(previewStyle)
	p.list.TrackScroll(p.scroll).Selectable().CopyData(markdown.CopyData)
}

func (p *preview) shown() bool { return p.list != nil && p.list.Valid() }

// openLink scrolls to a heading or opens a file. Web links go on to the browser.
func (p *preview) openLink(link string) bool {
	if name, ok := strings.CutPrefix(link, "#"); ok {
		if i, part, found := p.find(name); found && p.shown() {
			if part > 0 {
				p.place(ui.Current(), i, part, 5)
			} else {
				p.list.ScrollTo(i, s.Start, ui.Smooth)
			}
		}

		return true
	}
	if _, _, ok := localLink(link); !ok || p.openFile == nil {
		return false
	}
	p.openFile(link)

	return true
}

// find returns the block of a heading, by the name a link gives it, and how far
// down the block it is: a document with footnotes is one block.
func (p *preview) find(name string) (block int, part float32, ok bool) {
	if plain, err := url.PathUnescape(name); err == nil {
		name = plain
	}
	name = strings.ToLower(name)
	if h, found := p.doc.heading(name); found {
		return h.block, p.part(h), true
	}
	block, ok = p.doc.anchors[name]

	return block, 0, ok
}

// part returns how far down its block a heading is, from 0 to 1.
func (p *preview) part(h heading) float32 {
	if h.block >= len(p.doc.starts) {
		return 0
	}
	text := p.doc.texts[h.block]
	blank := strings.Count(text[:len(text)-len(strings.TrimLeft(text, " \t\n"))], "\n")
	lines := strings.Count(text, "\n") + 1 - blank

	return min(float32(max(h.line-p.doc.starts[h.block]-blank, 0))/float32(lines), 1)
}

// goTo brings a heading to the top, or keeps it for when the text is parsed.
func (p *preview) goTo(c *ui.Context, name string) {
	if p.parsing || p.late || len(p.doc.texts) == 0 {
		p.anchor = name
		return
	}
	if i, part, ok := p.find(name); ok {
		// The view of a tab coming to the front is made after this.
		c.Post(func() { p.place(c, i, part, 5) })
	}
}

// lines returns the lines block i spans, of a text of lineCount lines.
func (p *preview) lines(i, lineCount int) (from, to int) {
	to = lineCount
	if i+1 < len(p.doc.starts) {
		to = p.doc.starts[i+1]
	}

	return min(p.doc.starts[i], lineCount), min(to, lineCount)
}

// place scrolls so that the point at part (0 to 1) of block i is at the top. A
// block out of view has no height yet: it is brought into view first, and placed
// when it is laid out.
func (p *preview) place(c *ui.Context, i int, part float32, tries int) {
	blocks := p.blocks.Peek()
	if !p.shown() || i >= len(blocks) {
		return
	}

	if row, made := p.rows[blocks[i].id]; made && row.Bounds().H > 0 {
		b := row.Bounds()
		if d := b.Y + part*b.H - p.list.Bounds().Y; d > 0.5 || d < -0.5 {
			p.list.ScrollBy(d)
		}

		return
	}

	p.list.ScrollTo(i, s.Start)
	if tries > 0 {
		c.Post(func() { p.place(c, i, part, tries-1) })
	}
}

// top returns the block at the top of the view, and how much of it is above.
func (p *preview) top() (i int, part float32, ok bool) {
	if !p.shown() {
		return 0, 0, false
	}

	y := p.list.Bounds().Y
	best, blocks := -1, p.blocks.Peek()
	var bounds ui.Rect

	first, last := p.list.Visible()
	for k := max(first, 0); k < min(last, len(blocks)); k++ {
		if row, made := p.rows[blocks[k].id]; made && (best < 0 || row.Bounds().Y <= y) {
			best, bounds = k, row.Bounds()
		}
	}
	if best < 0 || bounds.H <= 0 {
		return 0, 0, false
	}

	return best, min(max((y-bounds.Y)/bounds.H, 0), 1), true
}
