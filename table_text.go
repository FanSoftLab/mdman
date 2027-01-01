package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/markdown/parser"
	"golang.org/x/net/html"
)

// This file reads and writes tables. Markdown has neither merged cells nor tables
// without a row of headers: those are written as HTML. What a cell says is checked
// to be the same after each conversion, and a table that fails is not edited.

// tablePlace is a table of a document: its text is from start to end, and its lines
// but the first start with prefix, as in a quote or a list.
type tablePlace struct {
	start, end int
	prefix     string
}

var (
	tableTag  = regexp.MustCompile(`(?i)<table[\s>]`)
	breakTag  = regexp.MustCompile(`(?i)[ \t]*<br\s*/?>[ \t]*`)
	spaceRun  = regexp.MustCompile(`\s+`)
	brackets  = regexp.MustCompile(`\[[^\[\]]+\]`)
	pipeMarks = regexp.MustCompile(`\\*\|`)
)

// tableAt finds the table that the place at of text is in. The table is nil when it
// has something the editor of tables would lose.
func tableAt(text string, at int) (t *table, place tablePlace, found bool) {
	lineStart := strings.LastIndexByte(text[:at], '\n') + 1
	lineEnd := endOfLine(text, at)

	d := parser.New(extensions)
	d.Set(text)
	var raw []*parser.Block
	for i := range d.Len() {
		b := d.Block(i)
		if b.Kind == parser.HTMLBlock {
			raw = append(raw, b)
		}
		if b.Kind != parser.Table || b.Start > lineEnd || endOfLine(text, b.End) < at {
			continue
		}
		place = tablePlace{b.Start, endOfLine(text, b.End), prefixOf(text, b.Start)}

		return readMarkdownTable(place.cut(text), b.Align), place, true
	}

	from := 0
	for {
		m := tableTag.FindStringIndex(text[from:min(lineEnd, len(text))])
		if m == nil {
			return nil, place, false
		}
		start := from + m[0]
		from += m[1]
		if !slices.ContainsFunc(raw, func(b *parser.Block) bool { return b.Start <= start && start < b.End }) {
			continue
		}
		end, closed := tableEnd(text, start)
		if !closed {
			continue
		}
		if from = end; end < lineStart {
			continue
		}
		place = tablePlace{start, end, prefixOf(text, start)}

		return readHTMLTable(place.cut(text)), place, true
	}
}

func endOfLine(text string, at int) int {
	if i := strings.IndexByte(text[at:], '\n'); i >= 0 {
		return at + i
	}

	return len(text)
}

// prefixOf returns what continues the quote or the list that the block at start is
// in.
func prefixOf(text string, start int) string {
	before := text[strings.LastIndexByte(text[:start], '\n')+1 : start]
	if strings.Contains(before, "<") {
		return ""
	}

	return strings.Map(func(r rune) rune {
		if r == '>' || r == '\t' {
			return r
		}

		return ' '
	}, before)
}

// cut returns the text of the table without the prefixes.
func (p tablePlace) cut(text string) string {
	lines := strings.Split(text[p.start:p.end], "\n")
	for i, line := range lines[1:] {
		rest, ok := strings.CutPrefix(line, p.prefix)
		if !ok {
			rest = strings.TrimLeft(line, " \t")
			if strings.Contains(p.prefix, ">") {
				rest = strings.TrimLeft(line, " \t>")
			}
		}
		lines[i+1] = rest
	}

	return strings.Join(lines, "\n")
}

// put returns text, a table, with the prefixes.
func (p tablePlace) put(text string) string {
	lines := strings.Split(text, "\n")
	for i := range lines[1:] {
		lines[i+1] = strings.TrimRight(p.prefix+lines[i+1], " \t")
	}

	return strings.Join(lines, "\n")
}

// tableEnd returns where the table that starts at start ends.
func tableEnd(text string, start int) (int, bool) {
	z := html.NewTokenizer(strings.NewReader(text[start:]))
	at, depth := start, 0
	for {
		kind := z.Next()
		at += len(z.Raw())
		switch kind {
		case html.ErrorToken:
			return 0, false
		case html.StartTagToken, html.EndTagToken:
			if name, _ := z.TagName(); string(name) != "table" {
				continue
			}
			if kind == html.StartTagToken {
				depth++
			} else if depth--; depth == 0 {
				return at, true
			}
		}
	}
}

// Markdown.

func readMarkdownTable(src string, aligns []parser.Align) *table {
	t := &table{}
	width := 0
	for i, line := range strings.Split(src, "\n") {
		if i == 1 {
			continue // the line of dashes
		}
		var row []*tableCell
		for _, text := range splitRow(line) {
			row = append(row, &tableCell{text: joinLines(text), header: i == 0})
		}
		width = max(width, len(row))
		t.rows = append(t.rows, row)
	}
	names := map[parser.Align]string{parser.AlignLeft: alignLeft, parser.AlignCenter: alignCenter, parser.AlignRight: alignRight}
	for i := range t.rows {
		for len(t.rows[i]) < width {
			t.rows[i] = append(t.rows[i], &tableCell{header: i == 0})
		}
		for c, cell := range t.rows[i] {
			if c < len(aligns) {
				cell.align = names[aligns[c]]
			}
		}
	}

	return t
}

// splitRow returns the cells of a line of a Markdown table.
func splitRow(line string) (cells []string) {
	line = strings.TrimPrefix(strings.TrimSpace(line), "|")
	from := 0
	for i := range len(line) {
		if line[i] == '|' && (i == 0 || line[i-1] != '\\') {
			cells = append(cells, line[from:i])
			from = i + 1
		}
	}
	if from < len(line) || len(cells) == 0 {
		cells = append(cells, line[from:])
	}
	for i, c := range cells {
		cells[i] = strings.ReplaceAll(strings.TrimSpace(c), `\|`, "|")
	}

	return cells
}

// outsideCode changes the parts of text that are not in code spans.
func outsideCode(text string, change func(string) string) string {
	var out strings.Builder
	plain := 0
	for i := 0; i < len(text); {
		if text[i] == '\\' {
			i += 2
			continue
		}
		if text[i] != '`' {
			i++
			continue
		}
		n := ticks(text[i:])
		end := -1
		for j := i + n; j < len(text); {
			if text[j] != '`' {
				j++
				continue
			}
			m := ticks(text[j:])
			j += m
			if m == n {
				end = j
				break
			}
		}
		if end < 0 {
			i += n
			continue
		}
		out.WriteString(change(text[plain:i]))
		out.WriteString(text[i:end])
		i, plain = end, end
	}
	out.WriteString(change(text[plain:]))

	return out.String()
}

func ticks(text string) int { return len(text) - len(strings.TrimLeft(text, "`")) }

// joinLines shows each <br> as a line break.
func joinLines(text string) string {
	return outsideCode(text, func(s string) string { return breakTag.ReplaceAllString(s, "\n") })
}

// cellLine writes the text of a cell in one line.
func cellLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}

	return strings.Join(lines, "<br>")
}

var blockMark = regexp.MustCompile(`^(\d*)([^\w\s])`)

// paragraphLine is cellLine for a place where a text may start a list, a heading or
// another block, which it does not in a cell.
func paragraphLine(text string) string {
	line := cellLine(text)
	if !oneParagraph(line) {
		line = blockMark.ReplaceAllString(line, `$1\$2`)
	}

	return line
}

// markdownCell writes the text of a cell of a Markdown table. A pipe would end it.
func markdownCell(text string) string {
	return pipeMarks.ReplaceAllStringFunc(cellLine(text), func(m string) string {
		if len(m)%2 == 0 {
			return m // escaped already
		}

		return m[:len(m)-1] + `\|`
	})
}

// plain reports whether t can be written as Markdown.
func (t *table) plain() bool {
	if len(t.attrs) > 0 || t.merged(t.all()) {
		return false
	}
	for r, row := range t.rows {
		for c, cell := range row {
			if cell.header != (r == 0) || len(cell.attrs) > 0 || cell.align != t.rows[0][c].align {
				return false
			}
		}
	}

	return true
}

// String returns the text of t for a document.
func (t *table) String() string {
	if t.plain() {
		return t.markdown()
	}

	return t.html()
}

func (t *table) markdown() string {
	const maxPadded = 40 // longer cells make no even columns

	texts := make([][]string, t.height())
	widths := make([]int, t.width())
	for r, row := range t.rows {
		for c, cell := range row {
			text := markdownCell(cell.text)
			texts[r] = append(texts[r], text)
			if n := utf8.RuneCountInString(text); n <= maxPadded {
				widths[c] = max(widths[c], n, 3)
			}
		}
	}

	var out strings.Builder
	line := func(cells []string) {
		for c, text := range cells {
			out.WriteString("| " + text + strings.Repeat(" ", max(widths[c]-utf8.RuneCountInString(text), 0)+1))
		}
		out.WriteString("|")
	}
	line(texts[0])
	out.WriteString("\n")
	for c, cell := range t.rows[0] {
		left, right := "-", "-"
		if cell.align == alignLeft || cell.align == alignCenter {
			left = ":"
		}
		if cell.align == alignRight || cell.align == alignCenter {
			right = ":"
		}
		out.WriteString("| " + left + strings.Repeat("-", max(widths[c], 3)-2) + right + " ")
	}
	out.WriteString("|")
	for _, row := range texts[1:] {
		out.WriteString("\n")
		line(row)
	}

	return out.String()
}

// HTML.

func (t *table) html() string {
	var out strings.Builder
	areas := t.areas()
	out.WriteString("<table" + joinAttrs(t.attrs) + ">\n")
	head := t.height() > 1 && t.headerRow() && !slices.ContainsFunc(t.rows[0], func(c *tableCell) bool { return areas[c].r1 > 1 })
	for r, row := range t.rows {
		switch {
		case head && r == 0:
			out.WriteString("<thead>\n")
		case head && r == 1:
			out.WriteString("<tbody>\n")
		}
		out.WriteString("  <tr>\n")
		for c, cell := range row {
			at := areas[cell]
			if at.r0 != r || at.c0 != c {
				continue
			}
			name := "td"
			if cell.header {
				name = "th"
			}
			out.WriteString("    <" + name)
			if n := at.c1 - at.c0; n > 1 {
				out.WriteString(` colspan="` + strconv.Itoa(n) + `"`)
			}
			if n := at.r1 - at.r0; n > 1 {
				out.WriteString(` rowspan="` + strconv.Itoa(n) + `"`)
			}
			if cell.align != alignNone {
				out.WriteString(` align="` + cell.align + `"`)
			}
			out.WriteString(joinAttrs(cell.attrs) + ">")
			if in, ok := cellHTML(cell.text); ok {
				out.WriteString(in)
			} else {
				// Blank lines around let Markdown be Markdown inside HTML. An
				// indented end tag would be code after one.
				out.WriteString("\n\n" + paragraphLine(cell.text) + "\n\n")
			}
			out.WriteString("</" + name + ">\n")
		}
		out.WriteString("  </tr>\n")
		if head && r == 0 {
			out.WriteString("</thead>\n")
		}
	}
	if head {
		out.WriteString("</tbody>\n")
	}
	out.WriteString("</table>")

	return out.String()
}

func joinAttrs(attrs []string) string {
	if len(attrs) == 0 {
		return ""
	}

	return " " + strings.Join(attrs, " ")
}

// cellHTML returns the text of a cell as HTML. It returns false for text that is
// more as Markdown: math, footnotes and links defined elsewhere.
func cellHTML(text string) (string, bool) {
	if strings.TrimSpace(text) == "" {
		return "", true
	}
	d := parser.New(extensions)
	d.Set("| " + markdownCell(text) + " |\n|---|")
	for i := range d.Len() {
		if d.Block(i).Kind != parser.TableCell {
			continue
		}
		for _, n := range d.Inlines(i) {
			if n.Kind == parser.Math || n.Kind == parser.FootnoteRef || n.Kind == parser.Text && brackets.MatchString(n.Text) {
				return "", false
			}
		}
	}
	if brackets.MatchString(outsideCode(text, linksAway)) {
		return "", false
	}

	return inlineHTML(text)
}

var linkText = regexp.MustCompile(`\[[^\[\]]*\]\([^()]*\)`)

func linksAway(text string) string { return linkText.ReplaceAllString(text, "") }

// inlineHTML returns the HTML that the text of a cell makes in a Markdown table.
func inlineHTML(text string) (string, bool) {
	d := parser.New(parser.GFM)
	d.Set("| " + markdownCell(text) + " |\n|---|")
	_, in, ok := strings.Cut(d.HTML(), "<th>")
	end := strings.LastIndex(in, "</th>")
	if !ok || end < 0 {
		return "", false
	}

	return in[:end], true
}

// readHTMLTable returns nil for a table it cannot keep whole.
func readHTMLTable(src string) *table {
	nodes, pieces, ok := readHTML(src, extensions)
	if !ok {
		return nil
	}
	nodes = solid(nodes)
	if len(nodes) != 1 || nodes[0].Data != "table" {
		return nil
	}

	t := &table{attrs: attrsOf(nodes[0])}
	var trs []*html.Node
	for _, n := range solid(children(nodes[0])) {
		if (n.Data != "thead" && n.Data != "tbody") || len(n.Attr) > 0 {
			return nil
		}
		trs = append(trs, solid(children(n))...)
	}
	width, cells := 0, 0
	for r, tr := range trs {
		if tr.Data != "tr" || len(tr.Attr) > 0 {
			return nil
		}
		for len(t.rows) <= r {
			t.rows = append(t.rows, nil)
		}
		c := 0
		for _, n := range solid(children(tr)) {
			if n.Data != "td" && n.Data != "th" {
				return nil
			}
			cell, ok := readCell(n, pieces)
			if !ok {
				return nil
			}
			if wide(n, "colspan") || wide(n, "rowspan") {
				return nil
			}
			columns, tall := span(n, "colspan"), min(span(n, "rowspan"), len(trs)-r)
			if cells += columns * tall; cells > maxTableCells {
				return nil
			}
			for c < len(t.rows[r]) && t.rows[r][c] != nil {
				c++
			}
			for i := r; i < r+tall; i++ {
				if i >= len(t.rows) {
					t.rows = append(t.rows, nil)
				}
				for len(t.rows[i]) < c+columns {
					t.rows[i] = append(t.rows[i], nil)
				}
				for j := c; j < c+columns; j++ {
					if t.rows[i][j] != nil {
						return nil // cells over one another
					}
					t.rows[i][j] = cell
				}
			}
			c += columns
			width = max(width, c)
		}
	}
	if width == 0 {
		return nil
	}
	for r := range t.rows {
		for len(t.rows[r]) < width {
			t.rows[r] = append(t.rows[r], nil)
		}
		for c, cell := range t.rows[r] {
			if cell == nil {
				t.rows[r][c] = &tableCell{}
			}
		}
	}

	return t
}

// wide reports whether a span is one that span does not read as browsers do.
func wide(n *html.Node, key string) bool {
	i, err := strconv.Atoi(attr(n, key))

	return err == nil && (i < 1 || i != span(n, key))
}

// solid leaves the blank text between elements out.
func solid(nodes []*html.Node) []*html.Node {
	return slices.DeleteFunc(nodes, func(n *html.Node) bool {
		return n.Type == html.TextNode && strings.TrimSpace(n.Data) == ""
	})
}

func attrsOf(n *html.Node, but ...string) (out []string) {
	for _, a := range n.Attr {
		if !slices.Contains(but, a.Key) {
			out = append(out, a.Key+`="`+html.EscapeString(a.Val)+`"`)
		}
	}

	return out
}

func readCell(n *html.Node, pieces []string) (*tableCell, bool) {
	cell := &tableCell{header: n.Data == "th"}
	switch a := strings.ToLower(attr(n, "align")); a {
	case alignNone, alignLeft, alignCenter, alignRight:
		cell.align = a
		cell.attrs = attrsOf(n, "colspan", "rowspan", "align")
	default:
		cell.attrs = attrsOf(n, "colspan", "rowspan")
	}

	in := solid(children(n))
	if slices.ContainsFunc(in, func(n *html.Node) bool { return n.Data == holder }) {
		i, err := strconv.Atoi(attr(in[0], "data-n"))
		if len(in) != 1 || err != nil || i < 0 || i >= len(pieces) {
			return nil, false
		}
		cell.text = joinLines(spaceRun.ReplaceAllString(strings.TrimSpace(pieces[i]), " "))

		return cell, oneParagraph(pieces[i])
	}

	nodes := children(n)
	want, ok := sameHTML(nodes)
	if !ok {
		return nil, false
	}
	// The fewest marks that say the same.
	for _, write := range []func([]*html.Node) string{
		func(in []*html.Node) string { return markdownOf(in, false) },
		func(in []*html.Node) string { return markdownOf(in, true) },
		rawHTML,
	} {
		text := strings.TrimSpace(spaceRun.ReplaceAllString(write(nodes), " "))
		text = joinLines(text)
		got, ok := cellHTML(text)
		if !ok {
			continue
		}
		if back, ok := sameSource(got); ok && back == want {
			cell.text = text

			return cell, true
		}
	}

	return nil, false
}

func oneParagraph(text string) bool {
	d := parser.New(extensions)
	d.Set(text)
	n := 0
	for i := range d.Children(0) {
		if n++; d.Block(i).Kind != parser.Paragraph && d.Block(i).Kind != parser.MathBlock {
			return false
		}
	}

	return n == 1
}

// sameHTML writes nodes so that what shows the same is the same text. It returns
// false for what has no place in the line of a cell.
func sameHTML(nodes []*html.Node) (string, bool) {
	var out strings.Builder
	ok := true
	var write func(n *html.Node)
	write = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			out.WriteString(html.EscapeString(n.Data))
		case html.ElementNode:
			name := n.Data
			switch name {
			case "table", "pre", holder:
				ok = false
			case "b":
				name = "strong"
			case "i":
				name = "em"
			case "s":
				name = "del"
			}
			out.WriteString("<" + name + joinAttrs(slices.Sorted(slices.Values(attrsOf(n)))) + ">")
			for _, c := range children(n) {
				write(c)
			}
			out.WriteString("</" + name + ">")
		default:
			ok = false
		}
	}
	for _, n := range nodes {
		write(n)
	}
	text := spaceRun.ReplaceAllString(out.String(), " ")
	text = strings.ReplaceAll(strings.ReplaceAll(text, " <br>", "<br>"), "<br></br> ", "<br></br>")

	return strings.TrimSpace(text), ok
}

func sameSource(src string) (string, bool) {
	nodes, ok := parseHTML(src)
	if !ok {
		return "", false
	}

	return sameHTML(nodes)
}

func rawHTML(nodes []*html.Node) string {
	var out strings.Builder
	for _, n := range nodes {
		_ = html.Render(&out, n)
	}

	return out.String()
}

var markdownMarks = regexp.MustCompile("[\\\\`*_\\[\\]<>~$&]")

// markdownOf writes nodes as Markdown. The elements it has no marks for stay HTML.
func markdownOf(nodes []*html.Node, escape bool) string {
	var out strings.Builder
	for _, n := range nodes {
		if n.Type == html.TextNode {
			text := n.Data
			if escape {
				text = markdownMarks.ReplaceAllString(text, `\$0`)
			}
			out.WriteString(text)
			continue
		}
		in := markdownOf(children(n), escape)
		bare := len(n.Attr) == 0
		switch {
		case n.Data == "br":
			out.WriteString("<br>")
		case bare && (n.Data == "strong" || n.Data == "b"):
			out.WriteString(markBold + in + markBold)
		case bare && (n.Data == "em" || n.Data == "i"):
			out.WriteString("*" + in + "*")
		case bare && (n.Data == "del" || n.Data == "s"):
			out.WriteString(markStrike + in + markStrike)
		case bare && n.Data == "code":
			var text strings.Builder
			plainText(&text, n)
			fence := markCode
			for strings.Contains(text.String(), fence) {
				fence += markCode
			}
			pad := ""
			if strings.HasPrefix(text.String(), markCode) || strings.HasSuffix(text.String(), markCode) {
				pad = " "
			}
			out.WriteString(fence + pad + text.String() + pad + fence)
		case n.Data == "a" && len(n.Attr) == 1 && attr(n, "href") != "":
			if href := attr(n, "href"); href == in {
				out.WriteString(in)
			} else {
				out.WriteString("[" + in + "](" + target(href) + ")")
			}
		case n.Data == "img" && attr(n, "src") != "" && len(attrsOf(n, "src", "alt")) == 0:
			out.WriteString("![" + attr(n, "alt") + "](" + target(attr(n, "src")) + ")")
		default:
			shell := *n
			shell.FirstChild, shell.LastChild, shell.Parent, shell.PrevSibling, shell.NextSibling = nil, nil, nil, nil, nil
			tags := rawHTML([]*html.Node{&shell})
			if open, ok := strings.CutSuffix(tags, "</"+n.Data+">"); ok {
				out.WriteString(open + in + "</" + n.Data + ">")
			} else {
				out.WriteString(tags)
			}
		}
	}

	return out.String()
}

func target(address string) string {
	if strings.ContainsAny(address, " ()") {
		return "<" + address + ">"
	}

	return address
}
