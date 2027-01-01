package main

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// shape writes a table in short: a row a line, merged cells as the same text.
func shape(t *table) string {
	var lines []string
	for _, row := range t.rows {
		var cells []string
		for _, c := range row {
			text := strings.ReplaceAll(c.text, "\n", "/")
			if c.header {
				text += "^"
			}
			cells = append(cells, text)
		}
		lines = append(lines, strings.Join(cells, " "))
	}

	return strings.Join(lines, "\n")
}

func letters(rows, columns int) *table {
	t := newTable(rows, columns)
	for r, row := range t.rows {
		for c, cell := range row {
			cell.text = string(rune('a' + r*columns + c))
		}
	}

	return t
}

func TestTableOperations(t *testing.T) {
	merged := func(tb *table) { tb.merge(area{1, 0, 3, 2}) }
	for name, c := range map[string]struct {
		do   func(tb *table)
		want string
	}{
		"nothing":               {func(*table) {}, "a^ b^ c^\nd e f\ng h i"},
		"row at the top":        {func(tb *table) { tb.insertRows(0, 1) }, "^ ^ ^\na b c\nd e f\ng h i"},
		"row in the middle":     {func(tb *table) { tb.insertRows(2, 1) }, "a^ b^ c^\nd e f\n  \ng h i"},
		"row at the end":        {func(tb *table) { tb.insertRows(3, 1) }, "a^ b^ c^\nd e f\ng h i\n  "},
		"column at the left":    {func(tb *table) { tb.insertColumns(0, 1) }, "^ a^ b^ c^\n d e f\n g h i"},
		"column at the right":   {func(tb *table) { tb.insertColumns(3, 1) }, "a^ b^ c^ ^\nd e f \ng h i "},
		"without the top row":   {func(tb *table) { tb.deleteRows(0, 1) }, "d^ e^ f^\ng h i"},
		"without a column":      {func(tb *table) { tb.deleteColumns(1, 2) }, "a^ c^\nd f\ng i"},
		"all rows stay":         {func(tb *table) { tb.deleteRows(0, 3) }, "a^ b^ c^\nd e f\ng h i"},
		"merge":                 {merged, "a^ b^ c^\nd/e/g/h d/e/g/h f\nd/e/g/h d/e/g/h i"},
		"row inside a merge":    {func(tb *table) { merged(tb); tb.insertRows(2, 1) }, "a^ b^ c^\nd/e/g/h d/e/g/h f\nd/e/g/h d/e/g/h \nd/e/g/h d/e/g/h i"},
		"column inside a merge": {func(tb *table) { merged(tb); tb.insertColumns(1, 1) }, "a^ ^ b^ c^\nd/e/g/h d/e/g/h d/e/g/h f\nd/e/g/h d/e/g/h d/e/g/h i"},
		"row out of a merge":    {func(tb *table) { merged(tb); tb.deleteRows(1, 2) }, "a^ b^ c^\nd/e/g/h d/e/g/h i"},
		"split":                 {func(tb *table) { merged(tb); tb.split(tb.all()) }, "a^ b^ c^\nd/e/g/h  f\n  i"},
		"move a row to the top": {func(tb *table) { tb.moveRows(1, 2, false) }, "d^ e^ f^\na b c\ng h i"},
		"move two rows down":    {func(tb *table) { tb.moveRows(0, 2, true) }, "g^ h^ i^\na b c\nd e f"},
		"move a column":         {func(tb *table) { tb.moveColumns(0, 1, true) }, "b^ a^ c^\ne d f\nh g i"},
		"a merge is not torn":   {func(tb *table) { merged(tb); tb.moveRows(0, 1, true) }, "a^ b^ c^\nd/e/g/h d/e/g/h f\nd/e/g/h d/e/g/h i"},
		"headers at the left":   {func(tb *table) { tb.setHeaderColumn(true); tb.insertColumns(0, 1) }, "^ a^ b^ c^\n^ d e f\n^ g h i"},
		"only at the left":      {func(tb *table) { tb.setHeaderColumn(true); tb.setHeaderRow(false) }, "a^ b c\nd^ e f\ng^ h i"},
		"paste over the edge":   {func(tb *table) { tb.fill(2, 2, [][]string{{"1", "2"}, {"3"}}) }, "a^ b^ c^ ^\nd e f \ng h 1 2\n  3 "},
	} {
		tb := letters(3, 3)
		c.do(tb)
		if got := shape(tb); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, c.want)
		}
		if !tb.whole() {
			t.Errorf("%s: a torn cell", name)
		}
	}

	tb := letters(3, 3)
	merged(tb)
	if got := tb.grown(area{0, 1, 2, 2}); got != (area{0, 0, 3, 2}) {
		t.Errorf("grown to %v", got)
	}
}

func TestTableText(t *testing.T) {
	tb := letters(2, 2)
	tb.rows[0][0].text = "a | b\nlast"
	tb.setAlign(area{0, 1, 1, 2}, alignRight)
	want := "| a \\| b<br>last |   b |\n| -------------- | --: |\n| c              |   d |"
	want = strings.NewReplacer("  b |", "b   |", "  d |", "d   |").Replace(want)
	if got := tb.String(); got != want {
		t.Errorf("wrote\n%s\nwant\n%s", got, want)
	}
	tb.merge(area{0, 0, 1, 2})
	tb.rows[1][0].text = "**x** and $y$"
	tb.rows[1][1].text = "[l](u) `<br>`"
	want = `<table>
<thead>
  <tr>
    <th colspan="2">a | b<br>last<br>b</th>
  </tr>
</thead>
<tbody>
  <tr>
    <td>

**x** and $y$

</td>
    <td align="right"><a href="u">l</a> <code>&lt;br&gt;</code></td>
  </tr>
</tbody>
</table>`
	if got := tb.String(); got != want {
		t.Errorf("wrote\n%s\nwant\n%s", got, want)
	}
	if back := readHTMLTable(want); back == nil || back.String() != want {
		t.Errorf("read back %v", back)
	}
}

func TestTableAt(t *testing.T) {
	for name, c := range map[string]struct {
		doc  string // ¦ is the caret
		want string // "" when there is none, "-" when it cannot be edited
	}{
		"in a cell":        {"x\n\n| a | b |\n|---|---|\n| c¦ | d |\n\ny", "a^ b^\nc d"},
		"no outer pipes":   {"a | b\n--|--¦\nc | d", "a^ b^\nc d"},
		"before":           {"x¦\n\n| a |\n|---|\n", ""},
		"after":            {"| a |\n|---|\n\n¦", ""},
		"in code":          {"```\n| a |\n|--¦-|\n```", ""},
		"in a list":        {"- x\n\n  | a |\n  |---|\n  | b¦ |\n", "a^\nb"},
		"in a quote":       {"> | a |\n> |---|\n> | b¦ |\n", "a^\nb"},
		"too many cells":   {"| a |\n|---|\n| b | c¦ |", "a^ ^\nb c"},
		"empty cells":      {"| a || c |\n|---|---|---|\n|¦ | | |", "a^ ^ c^\n  "},
		"html":             {"<table><tr><td colspan=2>a</td></tr>\n<tr><td>b<td>c¦</tr></table>", "a a\nb c"},
		"html, other line": {"<table>\n<tr><td>a</td></tr>\n</table>\n\nx¦", ""},
		"html in code":     {"```\n<table><tr><td>¦a</td></tr></table>\n```", ""},
		"marks":            {"<table><tr><td><b>a</b> 1*2*3 <i>c</i></td></tr></table>¦", `**a** 1\*2\*3 *c*`},
		"other tags":       {"<table><tr><td>H<sub>2</sub>O<br/>x</td></tr></table>¦", "H<sub>2</sub>O/x"},
		"a list inside":    {"<table><tr><td><ul><li>a</li></ul></td></tr></table>¦", "<ul><li>a</li></ul>"},
		"nested":           {"<table><tr><td><table><tr><td>a¦</td></tr></table></td></tr></table>", "-"},
		"caption":          {"<table><caption>c</caption><tr><td>a¦</td></tr></table>", "-"},
		"a styled row":     {"<table><tr class=x><td>a¦</td></tr></table>", "-"},
		"code block":       {"<table><tr><td><pre>a\nb</pre>¦</td></tr></table>", "-"},
		"never closed":     {"<table><tr><td>a¦", ""},
	} {
		at := strings.Index(c.doc, "¦")
		got, place, found := tableAt(strings.Replace(c.doc, "¦", "", 1), at)
		switch {
		case !found:
			if c.want != "" {
				t.Errorf("%s: not found", name)
			}
		case got == nil:
			if c.want != "-" {
				t.Errorf("%s: not read", name)
			}
		case shape(got) != c.want:
			t.Errorf("%s: %q, want %q (%+v)", name, shape(got), c.want, place)
		}
	}
}

func TestTablePlace(t *testing.T) {
	doc := "1. x\n\n   | a |\n   |---|\n   | b |\n\n> > <table>\n> > <tr><td>\n> >\n> > $x$\n> >\n> > </td></tr></table>\n"
	_, place, _ := tableAt(doc, 12)
	if got := doc[:place.start] + place.put(place.cut(doc)) + doc[place.end:]; got != doc {
		t.Errorf("%q", got)
	}
	tb, place, _ := tableAt(doc, strings.Index(doc, "$"))
	if tb == nil || shape(tb) != "$x$" {
		t.Fatalf("read %v", tb)
	}
	if got := doc[:place.start] + place.put(place.cut(doc)) + doc[place.end:]; got != doc {
		t.Errorf("%q", got)
	}
}

// Whatever is done to a table, the text made of it reads back as the same table,
// and the parser of the preview finds the same cells.
func TestTableRoundTrips(t *testing.T) {
	words := []string{"", "", "word", "два", "**b**", "*i*", "a | b", `a \| b`, `\`, "`c|d`", "`<br>`", "x\ny", "[t](u)", "[t][r]", "$a|b$", "1 < 2 & 3", "<sub>2</sub>", "- a", "# h", "_", "*", "~~s~~", "a@b.cc", "https://a.b/c_d_e", "![i](p.png)", "&amp;", "[ ]", "`", "1*2*3", "a\n\nb", "@me #1", "<kbd>q</kbd>"}
	rnd := rand.New(rand.NewPCG(1, 2))
	for n := range 3000 {
		tb := newTable(1+rnd.IntN(4), 1+rnd.IntN(4))
		pick := func() area {
			r, c := rnd.IntN(tb.height()), rnd.IntN(tb.width())
			return tb.grown(area{r, c, r + 1 + rnd.IntN(tb.height()-r), c + 1 + rnd.IntN(tb.width()-c)})
		}
		for _, c := range tb.cells(tb.all()) {
			c.text = words[rnd.IntN(len(words))]
			if rnd.IntN(3) == 0 {
				c.text += " " + words[rnd.IntN(len(words))]
			}
			c.text = strings.TrimSpace(c.text)
		}
		for range rnd.IntN(6) {
			a := pick()
			switch rnd.IntN(12) {
			case 0:
				tb.insertRows(rnd.IntN(tb.height()+1), 1)
			case 1:
				tb.insertColumns(rnd.IntN(tb.width()+1), 1)
			case 2:
				tb.deleteRows(a.r0, a.r1)
			case 3:
				tb.deleteColumns(a.c0, a.c1)
			case 4:
				tb.merge(a)
			case 5:
				tb.split(a)
			case 6:
				tb.moveRows(a.r0, a.r1, rnd.IntN(2) == 0)
			case 7:
				tb.moveColumns(a.c0, a.c1, rnd.IntN(2) == 0)
			case 8:
				tb.setAlign(a, []string{alignNone, alignLeft, alignCenter, alignRight}[rnd.IntN(4)])
			case 9:
				tb.setHeaderRow(rnd.IntN(2) == 0)
			case 10:
				tb.setHeaderColumn(rnd.IntN(2) == 0)
			}
			if !tb.whole() {
				t.Fatalf("%d: torn: %q", n, shape(tb))
			}
		}
		text := tb.String()
		doc := "before\n\n" + text + "\n\nafter"
		back, place, found := tableAt(doc, 8+rnd.IntN(len(text)))
		if !found || back == nil {
			t.Fatalf("%d: not read (found %v):\n%s", n, found, text)
		}
		if doc[place.start:place.end] != text {
			t.Fatalf("%d: %q is not the table\n%s", n, doc[place.start:place.end], text)
		}
		if again := back.String(); again != text {
			t.Fatalf("%d: reads back as\n%s\nfrom\n%s", n, again, text)
		}
		if tb.plain() {
			d := parser.New(extensions)
			d.Set(text)
			cells := 0
			for i := range d.Len() {
				if d.Block(i).Kind == parser.TableCell {
					cells++
				}
			}
			if cells != tb.width()*tb.height() {
				t.Fatalf("%d: the parser sees %d cells of %d:\n%s", n, cells, tb.width()*tb.height(), text)
			}
		}
		if _, _, ok := readHTML(text, extensions); !tb.plain() && !ok {
			t.Fatalf("%d: the preview does not draw\n%s", n, text)
		}
	}
}
