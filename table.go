package main

import "slices"

// A table is a grid whose merged cells stand in each place they take: inserting
// and deleting rows and columns needs no arithmetic of spans.

// maxTableCells keeps the editor of tables fast.
const maxTableCells = 1500

// Alignments of cells, as HTML names them.
const (
	alignNone   = ""
	alignLeft   = "left"
	alignCenter = "center"
	alignRight  = "right"
)

type tableCell struct {
	text   string // Markdown, with a line break for each <br>
	align  string
	header bool
	attrs  []string // the other attributes of its HTML, as they were written
}

type table struct {
	rows  [][]*tableCell
	attrs []string
}

// area is the cells from row r0 and column c0 up to, not including, r1 and c1.
type area struct{ r0, c0, r1, c1 int }

func (a area) has(r, c int) bool { return r >= a.r0 && r < a.r1 && c >= a.c0 && c < a.c1 }
func (a area) count() int        { return (a.r1 - a.r0) * (a.c1 - a.c0) }

func (a area) union(b area) area {
	return area{min(a.r0, b.r0), min(a.c0, b.c0), max(a.r1, b.r1), max(a.c1, b.c1)}
}

// newTable returns an empty table with a row of headers.
func newTable(rows, columns int) *table {
	t := &table{}
	for range rows {
		t.rows = append(t.rows, blankRow(columns))
	}
	t.setHeaderRow(true)

	return t
}

func blankRow(columns int) []*tableCell {
	row := make([]*tableCell, columns)
	for i := range row {
		row[i] = &tableCell{}
	}

	return row
}

func (t *table) height() int { return len(t.rows) }
func (t *table) width() int  { return len(t.rows[0]) }
func (t *table) all() area   { return area{0, 0, t.height(), t.width()} }

// clone returns a copy that shares nothing with t.
func (t *table) clone() *table {
	made := map[*tableCell]*tableCell{}
	out := &table{attrs: t.attrs}
	for _, row := range t.rows {
		cells := make([]*tableCell, len(row))
		for i, c := range row {
			if made[c] == nil {
				same := *c
				made[c] = &same
			}
			cells[i] = made[c]
		}
		out.rows = append(out.rows, cells)
	}

	return out
}

// areas returns the place of each cell.
func (t *table) areas() map[*tableCell]area {
	out := map[*tableCell]area{}
	for r, row := range t.rows {
		for c, cell := range row {
			at := area{r, c, r + 1, c + 1}
			if was, ok := out[cell]; ok {
				at = at.union(was)
			}
			out[cell] = at
		}
	}

	return out
}

// whole reports whether each cell is a full rectangle.
func (t *table) whole() bool {
	places := map[*tableCell]int{}
	for _, row := range t.rows {
		for _, cell := range row {
			places[cell]++
		}
	}
	for cell, at := range t.areas() {
		if places[cell] != at.count() {
			return false
		}
	}

	return true
}

// grown returns a widened so that it cuts no merged cell.
func (t *table) grown(a area) area {
	areas := t.areas()
	for {
		was := a
		for r := was.r0; r < was.r1; r++ {
			for c := was.c0; c < was.c1; c++ {
				a = a.union(areas[t.rows[r][c]])
			}
		}
		if a == was {
			return a
		}
	}
}

// cells returns each cell of a once, in the order of reading.
func (t *table) cells(a area) (out []*tableCell) {
	seen := map[*tableCell]bool{}
	for _, row := range t.rows[a.r0:a.r1] {
		for _, cell := range row[a.c0:a.c1] {
			if !seen[cell] {
				seen[cell] = true
				out = append(out, cell)
			}
		}
	}

	return out
}

// headerRow reports whether all the cells at the top are headers.
func (t *table) headerRow() bool {
	return !slices.ContainsFunc(t.rows[0], func(c *tableCell) bool { return !c.header })
}

// headerColumn reports whether all the cells at the left are headers.
func (t *table) headerColumn() bool {
	if t.height() == 1 && t.headerRow() {
		return false
	}

	return !slices.ContainsFunc(t.rows, func(row []*tableCell) bool { return !row[0].header })
}

func (t *table) setHeaderRow(on bool) {
	column := t.headerColumn()
	for _, c := range t.rows[0] {
		c.header = on
	}
	if column {
		t.rows[0][0].header = true
	}
}

func (t *table) setHeaderColumn(on bool) {
	row := t.headerRow() && t.width() > 1
	for _, r := range t.rows {
		r[0].header = on
	}
	if row {
		t.rows[0][0].header = true
	}
}

// keepHeaders runs change, after which the headers are again the first row and
// column, whichever those are now.
func (t *table) keepHeaders(change func()) {
	row, column := t.headerRow(), t.headerColumn()
	if row {
		t.setHeaderRow(false)
	}
	if column {
		t.setHeaderColumn(false)
	}
	if row || column {
		t.rows[0][0].header = false
	}
	change()
	for i, r := range t.rows {
		for j, c := range r {
			c.header = c.header || row && i == 0 || column && j == 0
		}
	}
}

// insertRows puts n empty rows before row at. Cells merged across that place grow.
func (t *table) insertRows(at, n int) {
	t.keepHeaders(func() {
		for range n {
			row := blankRow(t.width())
			beside := t.rows[min(at, t.height()-1)]
			for c := range row {
				if at > 0 && at < t.height() && t.rows[at-1][c] == t.rows[at][c] {
					row[c] = t.rows[at][c]
				} else {
					row[c].align = beside[c].align
				}
			}
			t.rows = slices.Insert(t.rows, at, row)
		}
	})
}

// insertColumns puts n empty columns before column at.
func (t *table) insertColumns(at, n int) {
	t.keepHeaders(func() {
		for range n {
			for r, row := range t.rows {
				cell := &tableCell{}
				if at > 0 && at < len(row) && row[at-1] == row[at] {
					cell = row[at]
				}
				t.rows[r] = slices.Insert(row, at, cell)
			}
		}
	})
}

// deleteRows takes rows from..to away, but for the last row of the table.
func (t *table) deleteRows(from, to int) {
	if to-from >= t.height() {
		return
	}
	t.keepHeaders(func() { t.rows = slices.Delete(t.rows, from, to) })
}

func (t *table) deleteColumns(from, to int) {
	if to-from >= t.width() {
		return
	}
	t.keepHeaders(func() {
		for r := range t.rows {
			t.rows[r] = slices.Delete(t.rows[r], from, to)
		}
	})
}

// moveRows moves rows from..to by one place, down or up. It changes nothing and
// returns false at the edge, and where that would tear a merged cell.
func (t *table) moveRows(from, to int, down bool) bool {
	at, back := to, from
	if !down {
		at, back = from-1, to-1
	}
	if at < 0 || at >= t.height() {
		return false
	}
	next := t.clone()
	next.keepHeaders(func() {
		row := next.rows[at]
		next.rows = slices.Insert(slices.Delete(next.rows, at, at+1), back, row)
	})
	if !next.whole() {
		return false
	}
	t.rows = next.rows

	return true
}

func (t *table) moveColumns(from, to int, right bool) bool {
	at, back := to, from
	if !right {
		at, back = from-1, to-1
	}
	if at < 0 || at >= t.width() {
		return false
	}
	next := t.clone()
	next.keepHeaders(func() {
		for r, row := range next.rows {
			cell := row[at]
			next.rows[r] = slices.Insert(slices.Delete(row, at, at+1), back, cell)
		}
	})
	if !next.whole() {
		return false
	}
	t.rows = next.rows

	return true
}

// merge makes one cell of a, with the texts of all on lines of their own.
func (t *table) merge(a area) {
	first := t.rows[a.r0][a.c0]
	text := ""
	for _, c := range t.cells(a) {
		if text != "" && c.text != "" {
			text += "\n"
		}
		text += c.text
	}
	first.text = text
	for r := a.r0; r < a.r1; r++ {
		for c := a.c0; c < a.c1; c++ {
			t.rows[r][c] = first
		}
	}
}

// merged reports whether a has merged cells.
func (t *table) merged(a area) bool { return len(t.cells(a)) < a.count() }

// split takes the merged cells of a apart. The text stays in the first place.
func (t *table) split(a area) {
	t.keepHeaders(func() {
		seen := map[*tableCell]bool{}
		for r := a.r0; r < a.r1; r++ {
			for c := a.c0; c < a.c1; c++ {
				cell := t.rows[r][c]
				if seen[cell] {
					t.rows[r][c] = &tableCell{align: cell.align}
				}
				seen[cell] = true
			}
		}
	})
}

// setAlign aligns the columns of a, as Markdown aligns whole columns.
func (t *table) setAlign(a area, align string) {
	for _, c := range t.cells(area{0, a.c0, t.height(), a.c1}) {
		c.align = align
	}
}

// alignOf returns the alignment that all the cells of a have.
func (t *table) alignOf(a area) (string, bool) {
	cells := t.cells(a)
	for _, c := range cells {
		if c.align != cells[0].align {
			return "", false
		}
	}

	return cells[0].align, true
}

// fill writes texts from row r and column c on, and adds the rows and columns
// they need.
func (t *table) fill(r, c int, texts [][]string) {
	columns := 0
	for _, row := range texts {
		columns = max(columns, len(row))
	}
	if more := r + len(texts) - t.height(); more > 0 {
		t.insertRows(t.height(), more)
	}
	if more := c + columns - t.width(); more > 0 {
		t.insertColumns(t.width(), more)
	}
	areas := t.areas()
	for i, row := range texts {
		for j, text := range row {
			cell := t.rows[r+i][c+j]
			if at := areas[cell]; at.r0 == r+i && at.c0 == c+j {
				cell.text = text
			}
		}
	}
}
