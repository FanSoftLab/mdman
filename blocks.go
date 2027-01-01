package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// The syntax mdman reads: GitHub's, front matter and, unless it is turned off,
// $math$.
const (
	extensions = parser.Default | parser.ExtDollarMath | parser.ExtFrontmatter
	noMath     = extensions &^ (parser.ExtMath | parser.ExtDollarMath)
)

// parsed is a document cut into its top-level blocks. The preview shows each as
// a small document of its own, so only those in view are ever laid out.
type parsed struct {
	texts  []string
	starts []int // line each block begins on, from 0
	pads   []pad
	// anchors finds the block of a heading by its GitHub slug.
	anchors  map[string]int
	headings []heading
}

// heading is a line of the table of contents.
type heading struct {
	level       int
	text, slug  string
	line, block int // where it is, from 0
}

// heading returns the heading of a slug.
func (p *parsed) heading(slug string) (heading, bool) {
	for _, h := range p.headings {
		if h.slug == slug {
			return h, true
		}
	}

	return heading{}, false
}

// pad is the room above and below a block. It is less between the pieces of a list.
type pad struct{ top, bottom float32 }

const (
	blockPad = 6
	tightPad = 2
	loosePad = 5
)

// listPiece is the size at which a list is cut, between two items: made at once, a
// list of a thousand items stops the window for half a second.
const listPiece = 1500

// wholeLimit is the size up to which a document with footnotes stays in one
// piece: a footnote and its references must be in the same view.
const wholeLimit = 100_000

var (
	footnoteDef = regexp.MustCompile(`(?m)^ {0,3}\[\^[^\]\n]+\]:`)
	linkDef     = regexp.MustCompile(`(?m)^ {0,3}\[([^\]\n^][^\]\n]*)\]:[ \t]*\S.*$`)
	linkLabel   = regexp.MustCompile(`\[([^\[\]\n]+)\]`)
)

// parse cuts src into blocks. It is safe to run on any goroutine.
func parse(src string, ext parser.Extensions) parsed {
	d := parser.New(ext)
	d.Set(src)

	p := parsed{anchors: map[string]int{}}
	whole := len(src) <= wholeLimit && hasFootnote(src)

	var top []int
	for i := range d.Children(0) {
		top = append(top, i)
	}

	var from []int
	numbers := map[string]int{} // the last one given to each slug
	joined := map[int]float32{} // pads of the cuts inside lists, by their place in from
	passed, line := 0, 0        // the source counted so far, and its lines
	next := 0                   // the block after the HTML being passed, which stays together
	for k, i := range top {
		alone := k >= next
		if alone && d.Block(i).Kind == parser.HTMLBlock {
			next = htmlGroup(d, top, k)
		}
		if len(from) == 0 {
			from = append(from, 0)
		} else if !whole && alone {
			// From the start of the line: the indentation is part of the block.
			from = append(from, strings.LastIndexByte(src[:d.Block(i).Start], '\n')+1)
		}

		if alone && !whole && d.Block(i).Kind == parser.List {
			for _, at := range cutList(d, i) {
				room := float32(tightPad)
				if strings.HasSuffix(strings.TrimRight(src[:at], " \t"), "\n\n") {
					room = loosePad
				}
				joined[len(from)] = room
				from = append(from, at)
			}
		}

		if d.Block(i).Kind == parser.Heading {
			text := parser.PlainText(d.Inlines(i))
			slug := markdown.Slug(text)
			name := slug
			for n := numbers[slug] + 1; ; n++ {
				if _, taken := p.anchors[name]; !taken {
					break
				}
				name = slug + "-" + strconv.Itoa(n)
				numbers[slug] = n
			}
			p.anchors[name] = len(from) - 1
			line += strings.Count(src[passed:d.Block(i).Start], "\n")
			passed = d.Block(i).Start
			p.headings = append(p.headings, heading{level: d.Block(i).Level, text: text, slug: name, line: line, block: len(from) - 1})
		}
	}

	defs := definitions(src)
	line = 0
	for i, at := range from {
		end := len(src)
		if i+1 < len(from) {
			end = from[i+1]
		}

		text := src[at:end]
		if strings.Contains(text, "<") {
			for _, m := range anchorTag.FindAllStringSubmatch(text, -1) {
				name := strings.ToLower(m[1])
				if _, taken := p.anchors[name]; !taken {
					p.anchors[name] = i
				}
			}
		}
		around := pad{blockPad, blockPad}
		if room, ok := joined[i]; ok {
			around.top = room
		}
		if room, ok := joined[i+1]; ok {
			around.bottom = room
		}
		p.pads = append(p.pads, around)
		p.starts = append(p.starts, line)
		p.texts = append(p.texts, withDefinitions(strings.TrimRight(text, " \t\n"), defs))
		line += strings.Count(text, "\n")
	}

	return p
}

// hasFootnote reports whether src defines a footnote.
func hasFootnote(src string) (found bool) {
	bracketLines(src, func(line string) bool {
		found = footnoteDef.MatchString(line)

		return !found
	})

	return found
}

// cutList returns where to cut list i, at the starts of items.
func cutList(d *parser.Document, i int) (cuts []int) {
	src := d.Source()
	last, first, n := d.Block(i).Start, 0, 0
	for item := range d.Children(i) {
		at := strings.LastIndexByte(src[:d.Block(item).Start], '\n') + 1
		number, ordered := itemNumber(src[at:])
		if n == 0 {
			first = number
		}
		// A piece counts from the number of its first item, so that must be the one
		// the whole list would show: it is not in a list of ones.
		if n > 0 && at-last >= listPiece && (!ordered || number == first+n) {
			cuts = append(cuts, at)
			last = at
		}
		n++
	}

	return cuts
}

// itemNumber reads the number an ordered item starts with.
func itemNumber(line string) (number int, ordered bool) {
	line = strings.TrimLeft(line, " ")
	digits := len(line) - len(strings.TrimLeft(line, "0123456789"))
	number, err := strconv.Atoi(line[:digits])

	return number, err == nil
}

// bracketLines calls fn with the lines that may be a definition, until it returns
// false. A regular expression over the whole text takes many times longer.
func bracketLines(src string, fn func(string) bool) {
	for at := 0; at < len(src); {
		end := strings.IndexByte(src[at:], '\n')
		if end < 0 {
			end = len(src)
		} else {
			end += at
		}
		line := src[at:end]
		if t := strings.TrimLeft(line, " "); len(line)-len(t) <= 3 && strings.HasPrefix(t, "[") && !fn(line) {
			return
		}
		at = end + 1
	}
}

// definitions returns the link definitions of src by their labels.
func definitions(src string) map[string]string {
	defs := map[string]string{}
	bracketLines(src, func(line string) bool {
		if m := linkDef.FindStringSubmatch(line); m != nil {
			if label := parser.NormalizeLabel(m[1]); defs[label] == "" {
				defs[label] = m[0]
			}
		}

		return true
	})

	return defs
}

// withDefinitions adds the link definitions that text uses from elsewhere in the
// document.
func withDefinitions(text string, defs map[string]string) string {
	if len(defs) == 0 || !strings.Contains(text, "[") {
		return text
	}

	added := map[string]bool{}
	out := text
	for _, m := range linkLabel.FindAllStringSubmatch(text, -1) {
		label := parser.NormalizeLabel(m[1])
		if def := defs[label]; def != "" && !added[label] && !strings.Contains(text, def) {
			added[label] = true
			out += "\n\n" + strings.TrimSpace(def)
		}
	}

	return out
}

// block is one row of the preview. It keeps its identity, and so its row, while
// the text around it changes.
type block struct {
	id   uint64
	text *ui.Signal[string]
	pad  *ui.Signal[pad]
	open map[int]*ui.Signal[bool] // of its <details>, by number

	plain   string // the words of the text plainOf, for searching
	plainOf string
}

// opened returns whether the n-th <details> of the block is open. The row goes
// when it is scrolled away, and this stays.
func (b *block) opened(n int, open bool) *ui.Signal[bool] {
	if b.open == nil {
		b.open = map[int]*ui.Signal[bool]{}
	}
	if b.open[n] == nil {
		b.open[n] = ui.NewSignal(open)
	}

	return b.open[n]
}

// reconcile returns the blocks for texts, reusing those of old: the unchanged
// ones before and after an edit stay as they are, and the ones in between take
// the new text in place. nextID gives ids to new blocks.
func reconcile(old []*block, texts []string, nextID *uint64) []*block {
	same := func(b *block, text string) bool { return b.text.Peek() == text }

	head := 0
	for head < len(old) && head < len(texts) && same(old[head], texts[head]) {
		head++
	}

	tail := 0
	for tail < len(old)-head && tail < len(texts)-head &&
		same(old[len(old)-1-tail], texts[len(texts)-1-tail]) {
		tail++
	}

	out := make([]*block, 0, len(texts))
	out = append(out, old[:head]...)

	reusable := old[head : len(old)-tail]
	for i, text := range texts[head : len(texts)-tail] {
		if i < len(reusable) {
			reusable[i].text.Set(text)
			out = append(out, reusable[i])

			continue
		}

		*nextID++
		out = append(out, &block{id: *nextID, text: ui.NewSignal(text), pad: ui.NewSignal(pad{blockPad, blockPad})})
	}

	return append(out, old[len(old)-tail:]...)
}
