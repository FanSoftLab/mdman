package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/FanSoftLab/mdman/locales"
)

// holder stands in the HTML for the Markdown written between its tags. The number
// of the piece is in its data-n.
const holder = "mdman-md"

func set(names string) map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(names) {
		m[n] = true
	}

	return m
}

var (
	// containers may hold Markdown after a blank line, up to their end tag.
	containers = set("details div center table section article figure p blockquote ul ol")
	// known tags are drawn. HTML with any other one, as script or a tag of some
	// XML, shows as it is written.
	known = set(`a abbr article b big blockquote br center cite code dd del details dfn div dl dt em
		figcaption figure footer h1 h2 h3 h4 h5 h6 header hr i img ins kbd li main mark nav ol p picture pre
		q s samp section small source span strike strong sub summary sup table tbody td tfoot th thead tr tt
		u ul var wbr ` + holder)
	inline = set("a abbr b big br cite code del dfn em i img ins kbd mark picture q s samp small span strike strong sub sup tt u var wbr")

	anchorTag  = regexp.MustCompile(`<[a-zA-Z][^<>]*?\s(?:id|name)\s*=\s*["']?([^"'\s<>]+)`)
	pictureTag = regexp.MustCompile(`(?i)<(?:a\s[^<>]*href|img\s|picture)`)
)

// tags calls fn with each tag of src.
func tags(src string, fn func(name string, kind html.TokenType)) {
	z := html.NewTokenizer(strings.NewReader(src))
	for {
		switch kind := z.Next(); kind {
		case html.ErrorToken:
			return
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			name, _ := z.TagName()
			fn(string(name), kind)
		}
	}
}

// openTags is the containers not closed yet.
type openTags []string

func (o *openTags) read(src string) {
	tags(src, func(name string, kind html.TokenType) {
		switch {
		case !containers[name] || kind == html.SelfClosingTagToken:
		case kind == html.StartTagToken:
			*o = append(*o, name)
		default:
			// The end of a container ends those left open inside it, as <p>.
			for i := len(*o) - 1; i >= 0; i-- {
				if (*o)[i] == name {
					*o = (*o)[:i]
					break
				}
			}
		}
	})
}

// htmlGroup returns the block after the last one of the HTML that starts at block
// i of top: with a container open, what follows up to its end tag is inside it.
func htmlGroup(d *parser.Document, top []int, i int) int {
	const maxBlocks = 300

	var open openTags
	for k := i; k < len(top) && k < i+maxBlocks; k++ {
		b := d.Block(top[k])
		if b.End-d.Block(top[i]).Start > wholeLimit {
			break
		}
		if b.Kind == parser.HTMLBlock {
			open.read(d.Lines(top[k]))
			if len(open) == 0 {
				return k + 1
			}
		}
	}

	return i + 1 // never closed: the tag stands alone
}

// startsWithHTML tells the blocks of the preview that htmlView shows.
func startsWithHTML(text string) bool {
	if !strings.HasPrefix(strings.TrimLeft(text, " \n"), "<") {
		return false
	}
	d := parser.New(extensions)
	d.Set(text)
	for i := range d.Children(0) {
		return d.Block(i).Kind == parser.HTMLBlock
	}

	return false
}

// readHTML reads a block of HTML and the Markdown inside it. It returns false for
// HTML that is not drawn.
func readHTML(text string, ext parser.Extensions) (nodes []*html.Node, pieces []string, ok bool) {
	d := parser.New(ext)
	d.Set(text)
	defs := definitions(text)

	var src strings.Builder
	from := -1 // start of the Markdown being passed
	flush := func(to int) {
		if from >= 0 {
			fmt.Fprintf(&src, `<%s data-n="%d"></%s>`, holder, len(pieces), holder)
			pieces = append(pieces, withDefinitions(strings.TrimRight(text[from:to], " \t\n"), defs))
			from = -1
		}
	}
	for i := range d.Children(0) {
		b := d.Block(i)
		start := strings.LastIndexByte(text[:b.Start], '\n') + 1
		if b.Kind == parser.HTMLBlock {
			flush(start)
			src.WriteString(d.Lines(i))
		} else if from < 0 {
			from = start
		}
	}
	flush(len(text))

	nodes, ok = parseHTML(src.String())

	return nodes, pieces, ok
}

func parseHTML(src string) ([]*html.Node, bool) {
	ok := true
	tags(src, func(name string, _ html.TokenType) { ok = ok && known[name] })
	if !ok {
		return nil, false
	}
	nodes, err := html.ParseFragment(strings.NewReader(src), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})

	return nodes, err == nil
}

// htmlView draws the HTML of a document.
type htmlView struct {
	p      *preview
	pieces []string
	size   float32
	th     *markdown.Theme
	// opened returns the state of the n-th <details>, which outlives the row.
	opened  func(n int, open bool) *ui.Signal[bool]
	details int
}

func newState(_ int, open bool) *ui.Signal[bool] { return ui.NewSignal(open) }

func (p *preview) newHTML(pieces []string, opened func(int, bool) *ui.Signal[bool]) *htmlView {
	th := markdown.DefaultTheme(ui.Current().Theme())
	th.Link = linkTheme.Link

	return &htmlView{p: p, pieces: pieces, th: th, size: th.FontSize, opened: opened}
}

var (
	htmlColumn = s.Of(s.Width(s.Fill), s.Gap(10))
	codeText   = s.Font("monospace")
	quoteBox   = s.Of(s.Width(s.Fill), s.Padding(2, 0, 2, 14), s.Gap(8))
	mutedText  = s.TextColor(s.Palette.TextMuted)
)

// html makes a block of HTML.
func (p *preview) html(text string, opened func(int, bool) *ui.Signal[bool]) {
	nodes, pieces, ok := readHTML(text, p.opts.Extensions)
	if !ok {
		markdown.View(text, p.plain)

		return
	}
	v := p.newHTML(pieces, opened)
	ui.Column().Style(htmlColumn).Children(func() { v.blocks(nodes, s.Start) })
}

// paragraph is markdown.Options.Block: it takes the paragraphs with links and
// pictures written as HTML, which markdown.View shows as text.
func (p *preview) paragraph(d *parser.Document, i int) bool {
	b := d.Block(i)
	if b.Kind != parser.Paragraph {
		return false
	}
	text := d.Source()[b.Start:b.End]
	if !pictureTag.MatchString(text) || b.Parent != 0 && strings.Contains(text, "\n") {
		return false
	}
	nodes, ok := markdownHTML(withDefinitions(text, definitions(d.Source())), p.opts.Extensions)
	if !ok {
		return false
	}
	v := p.newHTML(nil, newState)
	ui.Column().Style(htmlColumn).Children(func() { v.blocks(nodes, s.Start) })

	return true
}

// markdownHTML returns the elements text makes. Those with math stay with
// markdown.View, which draws it.
func markdownHTML(text string, ext parser.Extensions) ([]*html.Node, bool) {
	d := parser.New(ext)
	d.Set(text)
	for i := range d.Children(0) {
		k := d.Block(i).Kind
		if k != parser.Paragraph && k != parser.Heading && k != parser.ThematicBreak {
			return nil, false
		}
		if slices.ContainsFunc(d.Inlines(i), func(n parser.Inline) bool { return n.Kind == parser.Math }) {
			return nil, false
		}
	}

	return parseHTML(d.HTML())
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

func alignOf(n *html.Node, align s.Alignment) s.Alignment {
	switch strings.ToLower(attr(n, "align")) {
	case "center":
		return s.Center
	case "right":
		return s.End
	case "left":
		return s.Start
	}

	return align
}

func children(n *html.Node) (out []*html.Node) {
	for c := range n.ChildNodes() {
		out = append(out, c)
	}

	return out
}

func isInline(n *html.Node) bool {
	return n.Type == html.TextNode || n.Type == html.ElementNode && inline[n.Data]
}

// blocks makes nodes one under another. Text and inline elements in a row make a
// paragraph.
func (v *htmlView) blocks(nodes []*html.Node, align s.Alignment) {
	for i := 0; i < len(nodes); i++ {
		if isInline(nodes[i]) {
			from := i
			for i+1 < len(nodes) && (isInline(nodes[i+1]) || nodes[i+1].Type == html.CommentNode) {
				i++
			}
			v.words(nodes[from:i+1], align, v.size, false)
		} else if nodes[i].Type == html.ElementNode {
			v.block(nodes[i], align)
		}
	}
}

func (v *htmlView) block(n *html.Node, align s.Alignment) {
	align = alignOf(n, align)
	in := children(n)

	switch n.Data {
	case holder:
		v.piece(n, align)
	case "center":
		v.blocks(in, s.Center)
	case "h1", "h2", "h3", "h4", "h5", "h6":
		h := v.th.Headings[n.Data[1]-'1']
		v.words(in, align, v.size*h.Size, true)
	case "hr":
		ui.Divider()
	case "details":
		v.detail(n, in, align)
	case "blockquote":
		ui.Column().Style(quoteBox, s.BorderColor(v.th.QuoteBar), s.BorderWidth(0, 0, 0, 3)).
			Children(func() { v.blocks(in, align) })
	case "pre":
		var text strings.Builder
		plainText(&text, n)
		fence := "```"
		for strings.Contains(text.String(), fence) {
			fence += "`"
		}
		markdown.View(fence+"\n"+strings.Trim(text.String(), "\n")+"\n"+fence, v.p.opts)
	case "ul", "ol":
		v.list(n, in, align)
	case "table":
		v.table(n)
	case "dd":
		ui.Column().Style(quoteBox).Children(func() { v.blocks(in, align) })
	case "dt":
		v.words(in, align, v.size, true)
	default: // div, p and the like
		v.blocks(in, align)
	}
}

// piece shows the Markdown inside the HTML. Aligned text becomes HTML itself, as
// markdown.View has no alignment.
func (v *htmlView) piece(n *html.Node, align s.Alignment) {
	i, err := strconv.Atoi(attr(n, "data-n"))
	if err != nil || i < 0 || i >= len(v.pieces) {
		return
	}
	if align != s.Start {
		if nodes, ok := markdownHTML(v.pieces[i], v.p.opts.Extensions); ok {
			v.blocks(nodes, align)
			return
		}
	}
	markdown.View(v.pieces[i], v.p.opts)
}

func (v *htmlView) detail(n *html.Node, in []*html.Node, align s.Alignment) {
	label := locales.Details()
	if i := slices.IndexFunc(in, func(c *html.Node) bool { return c.Data == "summary" && c.Type == html.ElementNode }); i >= 0 {
		var text strings.Builder
		plainText(&text, in[i])
		if t := strings.Join(strings.Fields(text.String()), " "); t != "" {
			label = t
		}
		in = slices.Delete(in, i, i+1)
	}
	open := slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "open" })
	state := v.opened(v.details, open)
	v.details++

	inner := *v
	inner.details = v.details * 100 // of the <details> inside this one
	ui.Collapsible(label, state, func() {
		w := inner
		ui.Column().Style(htmlColumn, s.Padding(4, 0, 4, 18)).Children(func() { w.blocks(in, align) })
	}).Style(fullWide)
}

func (v *htmlView) list(n *html.Node, in []*html.Node, align s.Alignment) {
	number, err := strconv.Atoi(attr(n, "start"))
	if err != nil {
		number = 1
	}
	ui.Column().Style(fullWide, s.Gap(4)).Children(func() {
		for _, li := range in {
			if li.Type != html.ElementNode {
				continue
			}
			mark := "•"
			if n.Data == "ol" {
				mark = strconv.Itoa(number) + "."
				number++
			}
			ui.Row().Style(fullWide, s.Gap(8)).Children(func() {
				ui.Text(mark).Style(mutedText, s.Width(v.size*1.2), s.TextAlign(s.End))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() { v.blocks(children(li), align) })
			})
		}
	})
}

// rows returns the rows of a table, those of nested tables left out.
func rows(n *html.Node) (out []*html.Node) {
	for c := range n.ChildNodes() {
		switch c.Data {
		case "tr":
			out = append(out, c)
		case "thead", "tbody", "tfoot":
			out = append(out, rows(c)...)
		}
	}

	return out
}

func span(n *html.Node, key string) int {
	i, _ := strconv.Atoi(attr(n, key))

	return min(max(i, 1), 50)
}

func (v *htmlView) table(n *html.Node) {
	var cells [][]*html.Node
	columns, tall := 0, false
	for _, tr := range rows(n) {
		var row []*html.Node
		width := 0
		for c := range tr.ChildNodes() {
			if c.Data == "td" || c.Data == "th" {
				row = append(row, c)
				width += span(c, "colspan")
				tall = tall || span(c, "rowspan") > 1
			}
		}
		cells = append(cells, row)
		columns = max(columns, width)
	}
	if columns == 0 {
		return
	}

	line := s.BorderColor(v.th.TableBorder)
	ui.Box().Style(s.Columns(s.Repeat(columns, s.FitContent())), s.AlignSelf(s.Start), asWide, line, s.BorderWidth(1, 0, 0, 1)).Children(func() {
		for _, row := range cells {
			for i, c := range row {
				align := alignOf(c, alignOf(c.Parent, s.Start))
				place := s.ColumnSpan(span(c, "colspan"))
				if i == 0 && !tall {
					place = s.Of(place, s.ColumnStart(1)) // a row before may be short
				}
				ui.Column().Style(s.Padding(6, 10), s.Gap(6), s.BorderWidth(0, 1, 1, 0), line, s.MinWidth(0),
					place, s.RowSpan(span(c, "rowspan"))).Children(func() {
					if c.Data == "th" {
						v.words(children(c), align, v.size, true)
					} else {
						v.blocks(children(c), align)
					}
				})
			}
		}
	})
}

func plainText(b *strings.Builder, n *html.Node) {
	switch {
	case n.Type == html.TextNode:
		b.WriteString(n.Data)
	case n.Data == "br":
		b.WriteByte('\n')
	}
	for c := range n.ChildNodes() {
		plainText(b, c)
	}
}

// look is how a run of words looks, from the elements it is in.
type look struct {
	bold, italic, code, strike, under, mark bool
	shift                                   float32 // of the baseline, in ems
	scale                                   float32
	href                                    string
}

func (l look) in(n *html.Node) look {
	switch n.Data {
	case "b", "strong":
		l.bold = true
	case "i", "em", "cite", "dfn", "var":
		l.italic = true
	case "code", "kbd", "samp", "tt":
		l.code = true
	case "s", "del", "strike":
		l.strike = true
	case "u", "ins":
		l.under = true
	case "mark":
		l.mark = true
	case "small":
		l.scale *= 0.85
	case "big":
		l.scale *= 1.2
	case "sub":
		l.scale, l.shift = l.scale*0.75, l.shift-0.2
	case "sup":
		l.scale, l.shift = l.scale*0.75, l.shift+0.35
	case "a":
		if href := attr(n, "href"); href != "" {
			l.href = href
		}
	}

	return l
}

// run is a piece of a paragraph: words, or a picture.
type run struct {
	text string
	look look
	img  *html.Node
}

// runs flattens nodes, with white space collapsed as HTML does.
func runs(nodes []*html.Node) []run {
	var out []run
	space := true // at the start of a line, where spaces go

	var walk func(n *html.Node, l look)
	walk = func(n *html.Node, l look) {
		switch {
		case n.Type == html.TextNode:
			var b strings.Builder
			for _, r := range n.Data {
				if r == ' ' || r == '\n' || r == '\t' || r == '\r' || r == '\f' {
					if !space {
						b.WriteByte(' ')
					}
					space = true
				} else {
					b.WriteRune(r)
					space = false
				}
			}
			if b.Len() > 0 {
				out = append(out, run{text: b.String(), look: l})
			}
		case n.Type != html.ElementNode:
		case n.Data == "br":
			out = append(out, run{text: "\n", look: l})
			space = true
		case n.Data == "img":
			out = append(out, run{img: pictured(n), look: l})
			space = false
		default:
			l = l.in(n)
			for c := range n.ChildNodes() {
				walk(c, l)
			}
		}
	}
	for _, n := range nodes {
		walk(n, look{scale: 1})
	}

	// No space or line break at the end.
	for len(out) > 0 && out[len(out)-1].img == nil {
		last := &out[len(out)-1]
		if last.text = strings.TrimRight(last.text, " \n"); last.text != "" {
			break
		}
		out = out[:len(out)-1]
	}

	return out
}

// pictured returns img with the address of the <source> for a dark window, when
// its <picture> has one and the window is dark.
func pictured(img *html.Node) *html.Node {
	if img.Parent == nil || img.Parent.Data != "picture" {
		return img
	}
	dark := ui.Current().Theme().Dark
	for c := range img.Parent.ChildNodes() {
		media, srcset := attr(c, "media"), strings.Fields(attr(c, "srcset"))
		if c.Data != "source" || len(srcset) == 0 {
			continue
		}
		if dark && strings.Contains(media, "dark") || !dark && strings.Contains(media, "light") {
			out := &html.Node{Type: html.ElementNode, Data: "img", Attr: []html.Attribute{{Key: "src", Val: strings.TrimSuffix(srcset[0], ",")}}}
			for _, a := range img.Attr {
				if a.Key != "src" {
					out.Attr = append(out.Attr, a)
				}
			}

			return out
		}
	}

	return img
}

// words makes a paragraph.
func (v *htmlView) words(nodes []*html.Node, align s.Alignment, size float32, bold bool) {
	parts := runs(nodes)
	if len(parts) == 0 {
		return
	}
	style := []s.Attr{s.Width(s.Fill), s.TextAlign(align), s.FontSize(size), s.LineHeight(1.5), s.TextColor(v.th.Text)}
	if bold {
		style = append(style, s.FontWeight(s.Semibold))
	}
	ui.RichText(func() {
		for _, r := range parts {
			v.run(r, size)
		}
	}).Style(style...)
}

func (v *htmlView) run(r run, size float32) {
	var el ui.Element
	if r.img != nil {
		el = v.picture(r.img, size)
	} else {
		el = ui.Text(r.text).Style(v.attrs(r.look, size)...)
	}
	if href := r.look.href; href != "" {
		c := ui.Current()
		el.OnClick(func() {
			if !v.p.openLink(href) && ui.SafeToOpen(href) {
				c.OpenURL(href)
			}
		})
	}
}

func (v *htmlView) attrs(l look, size float32) []s.Attr {
	var out []s.Attr
	add := func(on bool, a ...s.Attr) {
		if on {
			out = append(out, a...)
		}
	}
	add(l.bold, s.FontWeight(s.Semibold))
	add(l.italic, s.Italic(true))
	add(l.strike, s.Strikethrough(true))
	add(l.under, s.Underline(true))
	add(l.mark, s.Background(v.th.Mark))
	add(l.scale != 1, s.FontSize(size*l.scale))
	add(l.shift != 0, s.BaselineShift(size*l.shift))
	add(l.code, codeText, s.FontSize(size*l.scale*0.875), s.Background(v.th.CodeBackground), s.Radius(4), s.Padding(1, 3))
	add(l.href != "", s.TextColor(v.th.Link), s.Hover(s.Underline(true)))

	return out
}

// length reads a width or height attribute: pixels, or a share of the room.
func length(value string) (share, px float32, ok bool) {
	number, percent := strings.CutSuffix(strings.TrimSpace(value), "%")
	n, err := strconv.ParseFloat(strings.TrimSuffix(number, "px"), 32)
	if err != nil || n <= 0 || n > 10_000 {
		return 0, 0, false
	}
	if percent {
		return float32(min(n/100, 1)), 0, true
	}

	return 0, float32(n), true
}

func (v *htmlView) picture(img *html.Node, size float32) ui.Element {
	pic := v.p.pictures.get(ui.Current(), attr(img, "src"))
	alt := attr(img, "alt")

	return ui.Column().Style(asWide).Children(func() {
		ui.Dynamic(func() {
			src := pic.Get()
			if src == nil {
				text := alt
				if text == "" {
					text = locales.ImageAlt()
				}
				ui.Text("["+text+"]").Style(mutedText, s.FontSize(size))

				return
			}

			w, h := sourceSize(src)
			if w <= 0 || h <= 0 {
				return
			}
			share := float32(0)
			if percent, px, ok := length(attr(img, "width")); ok && px > 0 {
				w, h = px, px*h/w
			} else if ok {
				share = percent
			} else if _, px, ok := length(attr(img, "height")); ok && px > 0 {
				w, h = px*w/h, px
			}
			if svg, ok := src.(*ui.SVG); ok {
				v.p.pictures.drawing(svg, w, h).element(w, h, share).Label(alt)
				return
			}
			fitted(w, h, share, func(p *ui.Painter, r ui.Rect) { p.Image(src, r, ui.Contain) }).Label(alt)
		})
	})
}

// fitted makes a box of w by h that draw paints. It gets smaller, and keeps its
// proportions, where there is less room. With share, it takes that part of the
// room, from 0 to 1.
func fitted(w, h, share float32, draw func(p *ui.Painter, r ui.Rect)) ui.Element {
	const unbounded = 1e6
	taken := float32(-1) // measured again in the width it took, it keeps it

	return ui.Box().Role(ui.RoleImage).Draw(draw).Measure(func(room, _ float32) (float32, float32) {
		width := min(w, room)
		if share > 0 && room < unbounded {
			if width = room; room != taken {
				width = room * share
			}
			taken = width
		}

		return width, width * h / max(w, 1)
	})
}

func sourceSize(src ui.ImageSource) (w, h float32) {
	switch src := src.(type) {
	case *ui.SVG:
		if src != nil {
			return src.Size()
		}
	case *ui.Bitmap:
		if src != nil {
			w, h := src.Size()
			return float32(w), float32(h)
		}
	}

	return 0, 0
}

// fileImages is markdown.FileImages, but returns a plain nil with an error. For a
// file that is not a picture that one returns a nil *ui.Bitmap, which the view takes
// for a picture, and panics.
func fileImages(dir string) func(url string) (ui.ImageSource, error) {
	load := markdown.FileImages(dir)

	return func(url string) (ui.ImageSource, error) {
		src, err := load(url)
		if err != nil {
			return nil, err
		}
		if w, h := sourceSize(src); w <= 0 || h <= 0 {
			return nil, errNotPicture
		}

		return src, nil
	}
}

// pictures loads the pictures of HTML, each once. It is for the main thread only.
type pictures struct {
	load func(url string) (ui.ImageSource, error) // nil without a folder
	kept map[string]*ui.Signal[ui.ImageSource]
	// drawn are the SVGs, for each size apart: a logo may show in two.
	drawn map[drawnKey]*drawing
}

type drawnKey struct {
	svg  *ui.SVG
	w, h float32
}

func (p *pictures) drawing(svg *ui.SVG, w, h float32) *drawing {
	key := drawnKey{svg, w, h}
	if p.drawn == nil {
		p.drawn = map[drawnKey]*drawing{}
	}
	if p.drawn[key] == nil {
		p.drawn[key] = &drawing{svg: svg}
	}

	return p.drawn[key]
}

func (p *pictures) get(c *ui.Context, url string) *ui.Signal[ui.ImageSource] {
	if sig, ok := p.kept[url]; ok {
		return sig
	}
	if p.kept == nil {
		p.kept = map[string]*ui.Signal[ui.ImageSource]{}
	}
	sig := ui.NewSignal[ui.ImageSource](nil)
	p.kept[url] = sig
	if load := p.load; load != nil && url != "" {
		go func() {
			if src, err := load(url); err == nil {
				c.Post(func() { sig.Set(src) })
			}
		}()
	}

	return sig
}
