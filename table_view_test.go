package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// openTableAt opens the editor of tables with the caret at the mark ¦ of text.
func openTableAt(t *testing.T, text string) (*app, *ui.Tester, *tableEditor) {
	t.Helper()
	at := strings.Index(text, "¦")
	a, tt := openApp(t, strings.Replace(text, "¦", "", 1))
	a.doc().editor.Select(at, at)
	if err := tt.Click("Table"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	e := a.table.Peek()
	if e == nil {
		t.Fatal("no editor of tables")
	}

	return a, tt, e
}

func middle(t *testing.T, tt *ui.Tester, name string) ui.Point {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("no %s", name)
	}

	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func click(t *testing.T, tt *ui.Tester, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
	}
}

func TestNewTable(t *testing.T) {
	a, tt, e := openTableAt(t, "before¦\n\nafter")
	for i, word := range []string{"Name", "Price", "", "Tea", "a|b"} {
		if i > 0 {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
		}
		tt.Type(word)
	}
	if got := shape(e.table); got != "Name^ Price^ ^\nTea a|b \n  " {
		t.Fatalf("typed %q", got)
	}
	click(t, tt, "C2") // the cell, by the name of its place
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Type("last")
	tt.Key(0, ui.KeyTab) // past the last cell
	tt.Advance(time.Second)
	tt.Type("more")
	if got := shape(e.table); got != "Name^ Price^ ^\nTea a|b x\n  last\nmore  " {
		t.Fatalf("typed %q", got)
	}
	click(t, tt, "Insert")
	want := "before\n\n| Name | Price | |\n"
	if got := strings.Join(strings.Fields(a.text()), " "); !strings.HasPrefix(got, strings.Join(strings.Fields(want), " ")) || !strings.HasSuffix(a.text(), "|\n\nafter") {
		t.Errorf("wrote\n%s", a.text())
	}
	if a.table.Peek() != nil || !tt.Focused("Document text") {
		t.Error("the document has not the keyboard back")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.text() != "before\n\nafter" {
		t.Errorf("undo left\n%s", a.text())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

const smallTable = "x\n\n| a | b | c |\n|---|---|---|\n| d¦ | e | f |\n| g | h | i |\n\ny\n"

func TestEditTable(t *testing.T) {
	a, tt, e := openTableAt(t, smallTable)
	tt.Drag(middle(t, tt, "A2"), middle(t, tt, "B3"))
	tt.Advance(time.Second)
	if got := e.selected.Peek(); got != (area{1, 0, 3, 2}) {
		t.Fatalf("the drag selected %v", got)
	}
	click(t, tt, "Merge")
	if !has(tt, "saved as HTML") {
		t.Errorf("no word of HTML: %q", tt.Texts())
	}
	click(t, tt, "Add a row", "Add a column", "Header row")
	if got := shape(e.table); got != "a b c \nd/e/g/h d/e/g/h f \nd/e/g/h d/e/g/h i \n   " {
		t.Errorf("made %q", got)
	}
	click(t, tt, "Undo", "Undo", "Undo", "Undo")
	if !e.table.plain() || e.row.Peek() != true {
		t.Errorf("undo left %q", shape(e.table))
	}
	click(t, tt, "Redo", "Apply")
	if got := a.text(); !strings.HasPrefix(got, "x\n\n<table>\n<thead>\n") || !strings.HasSuffix(got, "</table>\n\ny\n") ||
		!strings.Contains(got, `<td colspan="2" rowspan="2">d<br>e<br>g<br>h</td>`) {
		t.Errorf("wrote\n%s", got)
	}

	// The HTML opens again, and split it is Markdown again.
	at := strings.Index(a.text(), "rowspan")
	a.doc().editor.Select(at, at)
	click(t, tt, "Table", "A2", "Split", "Apply")
	if got := a.text(); !strings.Contains(got, "| d<br>e<br>g<br>h |     | f   |") {
		t.Errorf("wrote\n%s", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestTableKeys(t *testing.T) {
	_, tt, e := openTableAt(t, smallTable)
	click(t, tt, "A2")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if e.anchor != (spot{2, 1}) || !tt.Focused("B3") {
		t.Errorf("the arrows went to %v", e.anchor)
	}
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Frame()
	if got := e.selected.Peek(); got != (area{1, 1, 3, 3}) {
		t.Errorf("Shift selected %v", got)
	}
	click(t, tt, "B2")
	tt.Press(middle(t, tt, "C3"), ui.Shift)
	tt.Frame()
	tt.Release(middle(t, tt, "C3"))
	tt.Frame()
	if got := e.selected.Peek(); got != (area{1, 1, 3, 3}) || !tt.Focused("B2") {
		t.Errorf("Shift+click selected %v", got)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "e\tf\nh\ti" {
		t.Errorf("copied %q", got)
	}
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if got := shape(e.table); got != "a^ b^ c^\nd  \ng  " {
		t.Errorf("Delete left %q", got)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	tt.Key(0, ui.KeyEscape) // one cell again
	tt.Frame()
	if e.app.table.Peek() != e || e.many(e.selected.Peek()) {
		t.Error("Escape did more than end the selection")
	}
	click(t, tt, "C3")
	tt.SetClipboard("1\t2\n3\t\"4\n5\"\n")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if got := shape(e.table); got != "a^ b^ c^ ^\nd e f \ng h 1 2\n  3 4/5" {
		t.Errorf("the paste made %q", got)
	}
	click(t, tt, "Column B", "Column")
	click(t, tt, "Delete column")
	if got := shape(e.table); got != "a^ c^ ^\nd f \ng 1 2\n 3 4/5" {
		t.Errorf("without column B: %q", got)
	}
	click(t, tt, "A2")
	tt.Key(ui.Shift, ui.KeyHome)
	tt.Key(ui.Cmd, ui.KeyB)
	if got := e.table.rows[1][0].text; got != "**d**" {
		t.Errorf("Ctrl+B made %q", got)
	}
	tt.Key(ui.Cmd, ui.KeyB)
	if got := e.table.rows[1][0].text; got != "d" {
		t.Errorf("Ctrl+B again made %q", got)
	}
}

func TestTableKeepsWork(t *testing.T) {
	a, tt, e := openTableAt(t, smallTable)
	before := a.text()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if a.table.Peek() != nil {
		t.Fatal("Escape did not close an untouched table")
	}
	click(t, tt, "Table")
	tt.Type("!")
	e = a.table.Peek()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if a.table.Peek() != e || !has(tt, "Discard the changes") {
		t.Fatalf("no question: %q", tt.Texts())
	}
	click(t, tt, "Keep editing")
	if !strings.Contains(shape(e.table), "!") || !tt.Focused("A1") {
		t.Error("the work is gone")
	}
	tt.ClickAt(ui.Point{X: 5, Y: 790})
	tt.Advance(time.Second)
	click(t, tt, "Discard")
	if a.table.Peek() != nil || a.text() != before {
		t.Errorf("discarding left\n%s", a.text())
	}
	click(t, tt, "Table", "Delete table")
	if a.text() != "x\n\n\n\ny\n" {
		t.Errorf("deleting left %q", a.text())
	}
}

func TestTableTooComplex(t *testing.T) {
	a, tt := openApp(t, "<table><caption>c</caption><tr><td>a</td></tr></table>")
	click(t, tt, "Table")
	if a.table.Peek() != nil || !has(tt, "too complex") {
		t.Errorf("opened: %q", tt.Texts())
	}
}

// The largest table opens and changes without a wait.
func TestBigTable(t *testing.T) {
	row := strings.Repeat("| word ", 15) + "|\n"
	_, tt, e := openTableAt(t, "¦"+row+strings.Repeat("|---", 15)+"|\n"+strings.Repeat(row, 98))
	start := time.Now()
	e.addRows(1, 1)
	tt.Frame()
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("a row took %v", d)
	} else {
		t.Logf("a row took %v", d)
	}
	start = time.Now()
	tt.Type("x")
	tt.Frame()
	t.Logf("a letter took %v", time.Since(start))
}
