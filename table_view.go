package main

import (
	"encoding/csv"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FanSoftLab/mdman/locales"
)

// spot is a place in the grid.
type spot struct{ r, c int }

// tableState is what undo brings back.
type tableState struct {
	table        *table
	anchor, head spot
}

// tableEditor is the window that edits a table, while it is open.
type tableEditor struct {
	app   *app
	doc   *doc
	table *table
	place tablePlace
	was   string // the text of the table edited, "" for a new one

	// The selection goes from the anchor, the cell with the keyboard, to the head.
	anchor, head spot
	selected     *ui.Signal[area]
	// shape changes when the grid is to be made anew, state when anything does.
	shape, state *ui.Signal[int]
	row, column  *ui.Signal[bool] // the headers

	undo, redo []tableState
	typed      *tableCell // the cell that the last step of undo typed in
	inputs     map[*tableCell]*ui.TextAreaElement

	pressed bool  // the pointer selects cells
	left    *spot // the anchor before the press that moved the focus
	done    bool  // the window may close without asking
	asking  *ui.Signal[bool]
}

// openTable edits the table at the caret, or a new one where there is none.
func (a *app) openTable() {
	d := a.doc()
	text, at := d.editor.Buffer.Snapshot().String(), d.editor.Selection().Head
	t, place, found := tableAt(text, at)
	e := &tableEditor{
		app: a, doc: d, table: t, place: place,
		shape: ui.NewSignal(0), state: ui.NewSignal(0), asking: ui.NewSignal(false),
	}
	switch {
	case !found:
		e.table = newTable(3, 3)
	case t == nil || t.all().count() > maxTableCells:
		a.ctx.Toast(locales.TableTooComplex())
		return
	default:
		e.was = text[place.start:place.end]
	}
	e.selected = ui.NewSignal(e.table.grown(area{0, 0, 1, 1}))
	e.row, e.column = ui.NewSignal(e.table.headerRow()), ui.NewSignal(e.table.headerColumn())
	a.table.Set(e)
}

// hasTable reports whether the caret is in a table.
func (a *app) hasTable() bool {
	d := a.doc()
	_, _, found := tableAt(d.editor.Buffer.Snapshot().String(), d.editor.Selection().Head)

	return found
}

// save writes the table to the document.
func (e *tableEditor) save() {
	e.done = true
	st := e.doc.editor
	text := e.table.String()
	switch {
	case e.was == "":
		insertBlock(st, text, len(text), len(text))
	case len(e.undo) > 0:
		doc := st.Buffer.Snapshot().String()
		if e.place.end > len(doc) || doc[e.place.start:e.place.end] != e.was {
			// The file was loaded anew.
			at := strings.Index(doc, e.was)
			if at < 0 {
				insertBlock(st, text, len(text), len(text))
				break
			}
			e.place.start, e.place.end = at, at+len(e.was)
		}
		edit(st, e.place.start, e.place.start, editor.Edit{Start: e.place.start, End: e.place.end, Text: e.place.put(text)})
	}
	e.close()
}

// remove takes the table out of the document.
func (e *tableEditor) remove() {
	e.done = true
	st := e.doc.editor
	doc := st.Buffer.Snapshot().String()
	if start, end := e.place.start, e.place.end; end <= len(doc) && doc[start:end] == e.was {
		edit(st, start, start, cut(start, end-start))
	}
	e.close()
}

func (e *tableEditor) close() {
	e.done = true
	e.app.table.Set(nil)
	e.doc.focus()
}

// current is the cell with the keyboard.
func (e *tableEditor) current() *tableCell { return e.table.rows[e.anchor.r][e.anchor.c] }

// many reports whether more than one cell is selected.
func (e *tableEditor) many(a area) bool { return len(e.table.cells(a)) > 1 }

// pick selects the cells from anchor to head.
func (e *tableEditor) pick(anchor, head spot) {
	e.anchor, e.head = anchor, head
	e.selected.Set(e.table.grown(area{anchor.r, anchor.c, anchor.r + 1, anchor.c + 1}.
		union(area{head.r, head.c, head.r + 1, head.c + 1})))
}

// pickCell selects one cell, by its first place.
func (e *tableEditor) pickCell(c *tableCell) {
	at := e.table.areas()[c]
	e.pick(spot{at.r0, at.c0}, spot{at.r0, at.c0})
}

// focus gives the keyboard to the current cell.
func (e *tableEditor) focus() {
	if in := e.inputs[e.current()]; in != nil {
		in.Focus()
	}
}

func (e *tableEditor) keep() {
	e.undo = append(e.undo, tableState{e.table.clone(), e.anchor, e.head})
	e.redo = nil
	e.typed = nil
}

// change does something to the shape of the table, as a step of undo.
func (e *tableEditor) change(do func(a area)) {
	e.keep()
	do(e.selected.Peek())
	e.remake()
}

// remake shows the grid anew, with the selection inside it.
func (e *tableEditor) remake() {
	inside := func(at spot) spot { return spot{min(at.r, e.table.height()-1), min(at.c, e.table.width()-1)} }
	e.pick(inside(e.anchor), inside(e.head))
	e.row.Set(e.table.headerRow())
	e.column.Set(e.table.headerColumn())
	e.shape.Set(e.shape.Peek() + 1)
	e.state.Set(e.state.Peek() + 1)
}

// step goes back or forward in the history.
func (e *tableEditor) step(from, to *[]tableState) {
	if len(*from) == 0 {
		return
	}
	last := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, tableState{e.table, e.anchor, e.head})
	e.table, e.anchor, e.head, e.typed = last.table, last.anchor, last.head, nil
	e.remake()
}

// fits tells the user when the table would be too big.
func (e *tableEditor) fits(rows, columns int) bool {
	if rows*columns <= maxTableCells {
		return true
	}
	e.app.ctx.Toast(locales.TableTooBig())

	return false
}

func (e *tableEditor) addRows(at, n int) {
	if !e.fits(e.table.height()+n, e.table.width()) {
		return
	}
	e.change(func(area) {
		e.table.insertRows(at, n)
		e.anchor = spot{at, e.anchor.c}
		e.head = e.anchor
	})
}

func (e *tableEditor) addColumns(at, n int) {
	if !e.fits(e.table.height(), e.table.width()+n) {
		return
	}
	e.change(func(area) {
		e.table.insertColumns(at, n)
		e.anchor = spot{e.anchor.r, at}
		e.head = e.anchor
	})
}

// move moves the selected rows or columns. Nothing changes where they cannot go.
func (e *tableEditor) move(rows, on bool) {
	a := e.selected.Peek()
	next := e.table.clone()
	by := 1
	if !on {
		by = -1
	}
	if rows && next.moveRows(a.r0, a.r1, on) {
		e.change(func(area) { e.table, e.anchor.r, e.head.r = next, e.anchor.r+by, e.head.r+by })
	} else if !rows && next.moveColumns(a.c0, a.c1, on) {
		e.change(func(area) { e.table, e.anchor.c, e.head.c = next, e.anchor.c+by, e.head.c+by })
	}
}

func (e *tableEditor) canMove(rows, on bool) bool {
	a, next := e.selected.Peek(), e.table.clone()
	if rows {
		return next.moveRows(a.r0, a.r1, on)
	}

	return next.moveColumns(a.c0, a.c1, on)
}

func (e *tableEditor) clear() {
	e.change(func(a area) {
		for _, c := range e.table.cells(a) {
			c.text = ""
		}
	})
}

func (e *tableEditor) merge() {
	if !e.many(e.selected.Peek()) {
		return
	}
	e.change(func(a area) {
		e.table.merge(a)
		e.anchor = spot{a.r0, a.c0}
		e.head = e.anchor
	})
}

func (e *tableEditor) split() {
	if e.table.merged(e.selected.Peek()) {
		e.change(func(a area) { e.table.split(a) })
	}
}

// header makes the first row or column headers, or not.
func (e *tableEditor) header(on *ui.Signal[bool], is func() bool, set func(bool)) {
	ui.Watch(on.Get, func(want, _ bool) {
		if want != is() {
			e.change(func(area) { set(want) })
		}
	})
}

// next moves the keyboard by n cells in the order of reading. A row is added after
// the last one.
func (e *tableEditor) next(n int) {
	cells := e.table.cells(e.table.all())
	for i, c := range cells {
		if c != e.current() {
			continue
		}
		switch i += n; {
		case i >= len(cells):
			e.addRows(e.table.height(), 1)
			e.pick(spot{e.table.height() - 1, 0}, spot{e.table.height() - 1, 0})
		case i >= 0:
			e.pickCell(cells[i])
			e.focus()
		}

		return
	}
}

// beside returns the place the arrows go to from the current cell.
func (e *tableEditor) beside(dr, dc int) (spot, bool) {
	at := e.table.areas()[e.current()]
	to := e.anchor
	switch {
	case dr > 0:
		to.r = at.r1
	case dr < 0:
		to.r = at.r0 - 1
	case dc > 0:
		to.c = at.c1
	default:
		to.c = at.c0 - 1
	}

	return to, e.table.all().has(to.r, to.c)
}

func (e *tableEditor) goBeside(dr, dc int) bool {
	to, ok := e.beside(dr, dc)
	if ok {
		e.pick(to, to)
		e.focus()
	}

	return ok
}

// extend moves the head of the selection.
func (e *tableEditor) extend(dr, dc int) {
	a := e.selected.Peek()
	to := e.head
	// A merged cell is passed whole.
	for e.table.all().has(to.r+dr, to.c+dc) {
		to = spot{to.r + dr, to.c + dc}
		if e.pick(e.anchor, to); e.selected.Peek() != a {
			return
		}
	}
}

var arrows = map[ui.Key]spot{ui.KeyUp: {-1, 0}, ui.KeyDown: {1, 0}, ui.KeyLeft: {0, -1}, ui.KeyRight: {0, 1}}

// key takes the keys that a cell of a table has of its own.
func (e *tableEditor) key(in *ui.TextAreaElement, k ui.TextKey) bool {
	many := e.many(e.selected.Peek())
	if by, ok := arrows[k.Key]; ok {
		return e.arrow(in, k, by, many)
	}
	switch {
	case k.Key == ui.KeyTab && k.Mods == 0:
		e.next(1)
	case k.Key == ui.KeyTab && k.Mods == ui.Shift:
		e.next(-1)
	case k.Key == ui.KeyEnter && k.Mods == 0:
		e.goBeside(1, 0)
	case k.Key == ui.KeyEnter && k.Mods == ui.Cmd:
		e.save()
	case k.Key == ui.KeyEscape && many:
		e.pick(e.anchor, e.anchor)
	case (k.Key == ui.KeyDelete || k.Key == ui.KeyBackspace) && many:
		e.clear()
	case k.Key == ui.KeyZ && k.Mods == ui.Cmd:
		e.step(&e.undo, &e.redo)
	case k.Key == ui.KeyZ && k.Mods == ui.Cmd|ui.Shift, k.Key == ui.KeyY && k.Mods == ui.Cmd:
		e.step(&e.redo, &e.undo)
	case k.Key == ui.KeyC && k.Mods == ui.Cmd && many:
		e.copy()
	case k.Key == ui.KeyX && k.Mods == ui.Cmd && many:
		e.copy()
		e.clear()
	case k.Key == ui.KeyB && k.Mods == ui.Cmd:
		e.mark(in, k.Text(), markBold)
	case k.Key == ui.KeyI && k.Mods == ui.Cmd:
		e.mark(in, k.Text(), markItalic)
	default:
		return false
	}

	return true
}

// arrow leaves the cell where the caret can go no further in its text.
func (e *tableEditor) arrow(in *ui.TextAreaElement, k ui.TextKey, by spot, many bool) bool {
	if k.Mods&^ui.Shift != 0 {
		return false
	}
	text := []rune(k.Text())
	from, to := in.TextSelection()
	edge := false
	switch k.Key {
	case ui.KeyUp:
		edge = !strings.Contains(string(text[:from]), "\n")
	case ui.KeyDown:
		edge = !strings.Contains(string(text[to:]), "\n")
	case ui.KeyLeft:
		edge = from == 0 && to == 0
	case ui.KeyRight:
		edge = from == len(text)
	}
	if k.Mods == ui.Shift {
		if many || edge {
			e.extend(by.r, by.c)
		}

		return many || edge
	}

	return (many || edge) && e.goBeside(by.r, by.c)
}

// mark puts marker around the selected text of a cell, or takes it away.
func (e *tableEditor) mark(in *ui.TextAreaElement, text, marker string) {
	from, to := in.TextSelection()
	runes, n := []rune(text), len(marker)
	if from >= n && to+n <= len(runes) && string(runes[from-n:from]) == marker && string(runes[to:to+n]) == marker {
		in.ReplaceText(from-n, to+n, string(runes[from:to])).SetTextSelection(from-n, to-n)
		return
	}
	in.ReplaceText(from, to, marker+string(runes[from:to])+marker).SetTextSelection(from+n, to+n)
}

// copy puts the selected cells on the clipboard as a spreadsheet does.
func (e *tableEditor) copy() {
	var out strings.Builder
	w := csv.NewWriter(&out)
	w.Comma = '\t'
	a, areas := e.selected.Peek(), e.table.areas()
	for r := a.r0; r < a.r1; r++ {
		var row []string
		for c := a.c0; c < a.c1; c++ {
			text := ""
			if at := areas[e.table.rows[r][c]]; at.r0 == r && at.c0 == c {
				text = e.table.rows[r][c].text
			}
			row = append(row, text)
		}
		_ = w.Write(row) // to memory
	}
	w.Flush()
	e.app.ctx.Clipboard().SetText(strings.TrimSuffix(out.String(), "\n"))
}

// paste takes cells copied from a spreadsheet. Other text goes into the cell.
func (e *tableEditor) paste(text string) bool {
	if !strings.Contains(text, "\t") {
		return false
	}
	in := csv.NewReader(strings.NewReader(strings.TrimRight(text, "\r\n")))
	in.Comma, in.LazyQuotes, in.FieldsPerRecord = '\t', true, -1
	rows, err := in.ReadAll()
	if err != nil {
		return false
	}
	columns := 0
	for _, row := range rows {
		columns = max(columns, len(row))
	}
	a := e.selected.Peek()
	if e.fits(max(a.r0+len(rows), e.table.height()), max(a.c0+columns, e.table.width())) {
		e.change(func(area) {
			e.table.fill(a.r0, a.c0, rows)
			e.anchor = spot{a.r0, a.c0}
			e.head = spot{a.r0 + len(rows) - 1, a.c0 + columns - 1}
		})
	}

	return true
}

// write takes what was typed in a cell.
func (e *tableEditor) write(c *tableCell, text string) {
	if c.text == text {
		return
	}
	if e.typed != c {
		e.keep()
		e.typed = c
	}
	c.text = text
	if e.many(e.selected.Peek()) {
		e.pick(e.anchor, e.anchor)
	}
	e.state.Set(e.state.Peek() + 1)
}

// point selects cells with the pointer: a press takes one, a drag or a press with
// Shift those up to it.
func (e *tableEditor) point(c *tableCell, ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		e.pressed = true
		left := e.left
		e.left = nil
		if ev.Mods&ui.Shift == 0 {
			e.pickCell(c)
			return
		}
		if left != nil {
			e.anchor = *left
		}
		at := e.table.areas()[c]
		e.pick(e.anchor, spot{at.r0, at.c0})
	case ui.PointerMove:
		if !e.pressed {
			return
		}
		for other, in := range e.inputs {
			at := e.table.areas()[other]
			if b := in.Bounds(); ev.Window.X >= b.X && ev.Window.X < b.X+b.W && ev.Window.Y >= b.Y && ev.Window.Y < b.Y+b.H {
				if other != e.current() || e.many(e.selected.Peek()) {
					e.pick(e.anchor, spot{at.r0, at.c0})
				}

				return
			}
		}
	default:
		if e.pressed && e.many(e.selected.Peek()) {
			if in := e.inputs[e.current()]; in != nil {
				in.SetTextSelection(0, 0)
			}
			e.focus()
		}
		e.pressed = false
	}
}

var (
	tableTools = s.Of(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Wrap(true))
	tableTool  = s.Of(s.Height(30), s.Padding(0, 8), s.Gap(6), s.Align(s.Center), s.NoShrink(true), s.Background(s.Transparent), s.BorderColor(s.Transparent))
	tableGrid  = s.Of(s.Gap(1), s.Padding(1), s.Background(s.Palette.Border), s.Align(s.Stretch))
	tableStrip = s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted), s.FontSize(11), s.Padding(3, 0), s.Align(s.Center),
		s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
	tableStripOn = s.Of(s.Background(s.Palette.Accent.Alpha(0.22)), s.TextColor(s.Palette.Accent), s.FontWeight(s.Bold))
	tableAdd     = s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.Accent.Alpha(0.18)), s.TextColor(s.Palette.Accent)))
	tableCellBox = s.Of(s.Background(s.Palette.Background), s.Align(s.Stretch), s.MinHeight(36), s.MinWidth(0))
	tableHeader  = s.Of(s.Background(s.Palette.Surface))
	tableChosen  = s.Of(s.Background(s.Palette.Accent.Alpha(0.18)))
	// The border is there all the time, so that the text does not jump.
	tableInput   = s.Of(s.Width(s.Fill), s.MinHeight(0), s.Grow(1), s.Padding(6, 8), s.BorderWidth(2), s.BorderColor(s.Transparent), s.FontSize(14))
	tableCurrent = s.Of(s.BorderColor(s.Palette.Accent))
)

const (
	tableWidth     = 900  // of the window, at most
	tableShare     = 0.94 // of the app's window, at most
	tableMargin    = 24   // that the dialog leaves around
	tablePadding   = 20
	tableStripSize = 26
	tableCellWidth = 110
)

// tableDialog shows the editor of tables while there is one.
func (a *app) tableDialog() {
	var shown *tableEditor
	ui.Watch(a.table.Get, func(e, _ *tableEditor) {
		// Escape and a press outside do not throw work away.
		if e == nil && shown != nil && !shown.done && len(shown.undo) > 0 {
			shown.asking.Set(!shown.asking.Peek())
			a.table.Set(shown)

			return
		}
		if e == nil && shown != nil && !shown.done {
			shown.doc.focus()
		}
		shown = e
	})
	ui.DialogFor(a.table, func(e *tableEditor, panel ui.Element) { e.view(panel) })
}

func (e *tableEditor) view(panel ui.Element) {
	title := locales.EditTable
	if e.was == "" {
		title = locales.NewTable
	}
	panel.Label(title()).Style(s.Width(tableWidth), s.MaxWidth(s.Percent(100*tableShare)), s.MaxHeight(s.Percent(90)), s.Padding(18, tablePadding), s.Gap(12), s.Align(s.Stretch))
	e.header(e.row, func() bool { return e.table.headerRow() }, func(on bool) { e.table.setHeaderRow(on) })
	e.header(e.column, func() bool { return e.table.headerColumn() }, func(on bool) { e.table.setHeaderColumn(on) })

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Text(title).Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Spacer()
		ui.Checkbox(e.row, locales.HeaderRow())
		ui.Checkbox(e.column, locales.HeaderColumn())
	})
	e.tools()
	ui.Box().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(80), s.Overflow(s.ScrollBoth), s.Radius(6)).Children(func() {
		ui.Dynamic(func() {
			e.shape.Get()
			ui.Untrack(func() bool { e.grid(); return true })
		})
	})
	ui.Text(func() string {
		e.state.Get()
		if !e.table.plain() {
			return locales.TableAsHtml()
		}

		return locales.TableKeys()
	}).Style(small, muted)
	ui.Dynamic(func() { e.foot(e.asking.Get()) })
}

// tools change the cells selected. Each gives the keyboard back to the cell.
func (e *tableEditor) tools() {
	// able is for a tool that only some selections have a use for.
	able := func(is func(a area) bool) func() bool {
		return func() bool {
			e.state.Get()
			return !is(e.selected.Get())
		}
	}
	words := func(icon *ui.SVG, label func() string, more bool) ui.Element {
		return ui.Button("").Style(tableTool).Label(label).Children(func() {
			ui.Icon(icon).Style(toolIcon)
			ui.Text(label)
			if more {
				ui.Icon(iconDown).Style(s.Width(10), s.Height(10))
			}
		})
	}
	ui.Row().Style(tableTools).Children(func() {
		words(iconTableRow, locales.TableRow, true).PopoverMenuButton(e.rowMenu)
		words(iconTableColumn, locales.TableColumn, true).PopoverMenuButton(e.columnMenu)
		ui.Box().Style(divider)
		words(iconMerge, locales.MergeCells, false).Tooltip(locales.MergeHint).Disabled(able(e.many)).OnClick(e.merge)
		words(iconSplit, locales.SplitCells, false).Tooltip(locales.SplitHint).
			Disabled(able(func(a area) bool { return e.table.merged(a) })).OnClick(e.split)
		ui.Box().Style(divider)
		for _, it := range []struct {
			align string
			icon  *ui.SVG
			label func() string
		}{{alignLeft, iconAlignLeft, locales.AlignLeft}, {alignCenter, iconAlignCenter, locales.AlignCenter}, {alignRight, iconAlignRight, locales.AlignRight}} {
			on := func() bool {
				e.state.Get()
				got, same := e.table.alignOf(e.selected.Get())

				return same && got == it.align
			}
			iconButton(it.icon, it.label).Style(s.When(on, s.Background(s.Palette.Accent.Alpha(0.2)))).OnClick(func() {
				to := it.align
				if ui.Untrack(on) {
					to = alignNone
				}
				e.change(func(a area) { e.table.setAlign(a, to) })
			})
		}
		ui.Box().Style(divider)
		iconButton(iconUndo, locales.Undo).Disabled(able(func(area) bool { return len(e.undo) > 0 })).OnClick(func() { e.step(&e.undo, &e.redo) })
		iconButton(iconRedo, locales.Redo).Disabled(able(func(area) bool { return len(e.redo) > 0 })).OnClick(func() { e.step(&e.redo, &e.undo) })
	})
}

func (e *tableEditor) rowMenu(m *ui.Menu) {
	a := e.selected.Peek()
	m.Item(locales.RowAbove()).OnClick(func() { e.addRows(a.r0, 1) })
	m.Item(locales.RowBelow()).OnClick(func() { e.addRows(a.r1, 1) })
	m.Separator()
	m.Item(locales.RowUp()).Disabled(!e.canMove(true, false)).OnClick(func() { e.move(true, false) })
	m.Item(locales.RowDown()).Disabled(!e.canMove(true, true)).OnClick(func() { e.move(true, true) })
	m.Separator()
	m.Item(locales.ClearCells()).OnClick(e.clear)
	label := locales.DeleteRow()
	if a.r1-a.r0 > 1 {
		label = locales.DeleteRows()
	}
	m.Item(label).Danger().Disabled(a.r1-a.r0 == e.table.height()).
		OnClick(func() {
			e.change(func(a area) { e.table.deleteRows(a.r0, a.r1); e.anchor.r, e.head = a.r0, spot{a.r0, e.anchor.c} })
		})
}

func (e *tableEditor) columnMenu(m *ui.Menu) {
	a := e.selected.Peek()
	m.Item(locales.ColumnLeft()).OnClick(func() { e.addColumns(a.c0, 1) })
	m.Item(locales.ColumnRight()).OnClick(func() { e.addColumns(a.c1, 1) })
	m.Separator()
	m.Item(locales.ColumnBack()).Disabled(!e.canMove(false, false)).OnClick(func() { e.move(false, false) })
	m.Item(locales.ColumnForward()).Disabled(!e.canMove(false, true)).OnClick(func() { e.move(false, true) })
	m.Separator()
	m.Item(locales.ClearCells()).OnClick(e.clear)
	label := locales.DeleteColumn()
	if a.c1-a.c0 > 1 {
		label = locales.DeleteColumns()
	}
	m.Item(label).Danger().Disabled(a.c1-a.c0 == e.table.width()).
		OnClick(func() {
			e.change(func(a area) { e.table.deleteColumns(a.c0, a.c1); e.anchor.c, e.head = a.c0, spot{e.anchor.r, a.c0} })
		})
}

// cellMenu is for a click with the other button.
func (e *tableEditor) cellMenu(m *ui.Menu) {
	m.EditItems()
	m.Separator()
	m.Submenu(locales.TableRow(), e.rowMenu)
	m.Submenu(locales.TableColumn(), e.columnMenu)
	a := e.selected.Peek()
	m.Item(locales.MergeCells()).Disabled(!e.many(a)).OnClick(e.merge)
	m.Item(locales.SplitCells()).Disabled(!e.table.merged(a)).OnClick(e.split)
}

// grid has the cells, with a strip at the top and at the left that selects columns
// and rows, and one at the right and at the bottom that adds them.
func (e *tableEditor) grid() {
	t := e.table
	rows, columns := t.height(), t.width()
	e.inputs = map[*tableCell]*ui.TextAreaElement{}
	tracks := []s.Track{s.Fixed(tableStripSize)}
	for range columns {
		tracks = append(tracks, s.Fr(1).Min(tableCellWidth))
	}
	tracks = append(tracks, s.Fixed(tableStripSize))
	at := func(r, c int) s.Attr { return s.Of(s.RowStart(r), s.ColumnStart(c)) }

	ui.Box().Style(tableGrid, s.Columns(s.Tracks(tracks...)),
		s.Dynamic(func() s.Attr {
			// What scrolls sideways has no width to fill: this is the room in the window.
			room := min(tableWidth, (e.app.ctx.Size().Get().Width-2*tableMargin)*tableShare) - 2*tablePadding - 2
			return s.Width(max(room, float32(columns*(tableCellWidth+1)+2*tableStripSize+3)))
		})).Children(func() {
		ui.Box().Style(tableStrip, at(1, 1)).OnClick(func() { e.pick(spot{}, spot{rows - 1, columns - 1}); e.focus() })
		for c := range columns {
			e.strip(columnName(c), locales.TableColumn()+" "+columnName(c), func(a area) bool { return c >= a.c0 && c < a.c1 },
				func(shift bool) {
					if !shift {
						e.anchor = spot{0, c}
					}
					e.pick(spot{0, e.anchor.c}, spot{rows - 1, c})
				}, e.columnMenu).Style(at(1, c+2))
		}
		for r := range rows {
			name := strconv.Itoa(r + 1)
			e.strip(name, locales.TableRow()+" "+name, func(a area) bool { return r >= a.r0 && r < a.r1 },
				func(shift bool) {
					if !shift {
						e.anchor = spot{r, 0}
					}
					e.pick(spot{e.anchor.r, 0}, spot{r, columns - 1})
				}, e.rowMenu).Style(at(r+2, 1))
		}
		areas := t.areas()
		for _, c := range t.cells(t.all()) {
			a := areas[c]
			e.cell(c, a, s.Of(at(a.r0+2, a.c0+2), s.RowSpan(a.r1-a.r0), s.ColumnSpan(a.c1-a.c0)))
		}
		add := func(label func() string, run func()) ui.Element {
			return ui.Box().Role(ui.RoleButton).Label(label).Tooltip(label).OnClick(run).
				Style(tableAdd, s.MinHeight(tableStripSize)).Children(func() { ui.Icon(iconPlus).Style(toolIcon) })
		}
		add(locales.AddColumn, func() { e.addColumns(e.table.width(), 1) }).Style(at(1, columns+2), s.RowSpan(rows+1))
		add(locales.AddRow, func() { e.addRows(e.table.height(), 1) }).Style(at(rows+2, 1), s.ColumnSpan(columns+2))
	})
}

// strip is the head of a row or a column.
func (e *tableEditor) strip(name, label string, on func(area) bool, pick func(shift bool), menu func(*ui.Menu)) ui.Element {
	return ui.Box().Style(tableStrip, s.When(func() bool { return on(e.selected.Get()) }, tableStripOn)).
		Role(ui.RoleButton).Label(label).Children(func() { ui.Text(name) }).
		OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerPress {
				return
			}
			// The menu is for the rows selected, when it opens on one of them.
			if ev.Button == 0 || !on(e.selected.Peek()) {
				pick(ev.Mods&ui.Shift != 0)
				e.focus()
			}
		}).ContextMenu(menu)
}

func (e *tableEditor) cell(c *tableCell, a area, place s.Attr) {
	text := ui.NewSignal(c.text)
	chosen := func() bool { return e.selected.Get().has(a.r0, a.c0) }
	ui.Column().Style(tableCellBox, place, s.When(c.header, tableHeader), s.When(func() bool {
		return chosen() && e.many(e.selected.Get())
	}, tableChosen)).Children(func() {
		in := ui.TextAreaBase(text).Lines(1, 200)
		in.OnChange(func() { e.write(c, text.Peek()) }).
			OnTextKey(func(k ui.TextKey) bool { return e.key(in, k) }).
			OnPaste(e.paste)
		if c.header {
			in.Placeholder(locales.HeaderCell)
		}
		align := map[string]s.Alignment{alignCenter: s.Center, alignRight: s.End}[c.align]
		in.Label(columnName(a.c0)+strconv.Itoa(a.r0+1)).
			Style(tableInput, s.TextAlign(align), s.When(c.header, s.FontWeight(s.Bold)), s.When(func() bool {
				return chosen() && e.current() == c
			}, tableCurrent)).
			OnPointer(func(ev ui.PointerEvent) { e.point(c, ev) }).
			OnFocus(func(on bool) {
				// A press moves the focus before it comes to point.
				if on && !e.pressed && e.current() != c {
					was := e.anchor
					e.left = &was
					e.pickCell(c)
				}
			}).ContextMenu(e.cellMenu)
		e.inputs[c] = in
		if c == e.current() {
			n := len([]rune(c.text))
			in.SetTextSelection(n, n).Focus()
		}
	})
}

// columnName names columns as spreadsheets do.
func columnName(c int) string {
	name := string(rune('A' + c%26))
	if c >= 26 {
		return columnName(c/26-1) + name
	}

	return name
}

// foot ends the work, and asks first when it would be lost.
func (e *tableEditor) foot(asking bool) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		if asking {
			ui.Text(locales.DiscardTable).Style(s.Grow(1), s.FontWeight(s.Semibold))
			ui.Button(locales.Discard).Style(s.TextColor(s.Palette.Danger)).OnClick(e.close)
			ui.PrimaryButton(locales.KeepEditing).OnClick(func() { e.asking.Set(false); e.focus() }).Focus()

			return
		}
		if e.was != "" {
			ui.Button(locales.DeleteTable).Style(s.TextColor(s.Palette.Danger)).OnClick(e.remove)
		}
		ui.Spacer()
		ui.Button(locales.Cancel).OnClick(e.close)
		label := locales.Apply
		if e.was == "" {
			label = locales.InsertTable
		}
		ui.PrimaryButton(label).OnClick(e.save)
	})
}
