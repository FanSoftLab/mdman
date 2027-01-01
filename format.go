package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

// The functions of this file change the text at the newest selection, each in one
// step of undo.

// Inline markers.
const (
	markBold   = "**"
	markItalic = "_"
	markStrike = "~~"
	markCode   = "`"
	markMath   = "$"
)

// edit makes the edits, which are in order and apart, and selects start to end of
// the new text.
func edit(st *editor.State, start, end int, edits ...editor.Edit) {
	st.Buffer.EndGroup()
	st.Buffer.Edit(edits...)
	st.Buffer.EndGroup()
	st.Select(start, end)
	st.Refresh()
}

// toggleInline puts marker on both sides of the selection or of the word at the
// caret, or takes it away.
func toggleInline(st *editor.State, marker string) {
	text, sel := st.Buffer.Snapshot(), st.Selection()
	start, end, n := sel.Start(), sel.End(), len(marker)

	if start != end {
		selected := text.Slice(start, end)
		switch {
		case len(selected) > 2*n && strings.HasPrefix(selected, marker) && strings.HasSuffix(selected, marker):
			edit(st, start, end-2*n, cut(start, n), cut(end-n, n))
		case start >= n && end+n <= text.Len() && text.Slice(start-n, start) == marker && text.Slice(end, end+n) == marker:
			edit(st, start-n, end-n, cut(start-n, n), cut(end, n))
		default:
			edit(st, start+n, end+n, put(start, marker), put(end, marker))
		}

		return
	}

	line := text.LineOf(start)
	from, to := text.LineStart(line), text.LineEnd(line)
	row := text.Slice(from, to)
	at := start - from
	if open, shut, ok := enclosingPair(row, at, marker); ok {
		edit(st, start-n, start-n, cut(from+open, n), cut(from+shut, n))
		return
	}

	before, after := row[:at], row[at:]
	insert := func(left, right string) {
		caret := start + len(left) + n
		edit(st, caret, caret, put(start, left+marker+marker+right))
	}
	// Markers beside others would join them: a space keeps the pairs apart.
	switch {
	case strings.HasSuffix(before, marker):
		insert(" ", "")
	case strings.HasPrefix(after, marker):
		insert("", " ")
	default:
		left, right := wordAround(row, at)
		switch {
		case left < right:
			caret := from + right + 2*n
			edit(st, caret, caret, put(from+left, marker), put(from+right, marker))
		case before != "" && !endsWithSpace(before):
			insert(" ", "")
		default:
			insert("", "")
		}
	}
}

func put(at int, text string) editor.Edit { return editor.Edit{Start: at, End: at, Text: text} }
func cut(at, n int) editor.Edit           { return editor.Edit{Start: at, End: at + n} }

func endsWithSpace(text string) bool {
	r, _ := utf8.DecodeLastRuneInString(text)

	return unicode.IsSpace(r)
}

func isWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r)
}

// wordAround returns the word of row that the caret at is in or beside.
func wordAround(row string, at int) (from, to int) {
	notWord := func(r rune) bool { return !isWord(r) }
	to = len(row)
	if i := strings.IndexFunc(row[at:], notWord); i >= 0 {
		to = at + i
	}
	if i := strings.LastIndexFunc(row[:at], notWord); i >= 0 {
		_, size := utf8.DecodeRuneInString(row[i:])
		from = i + size
	}

	return from, to
}

// enclosingPair finds the pair of markers around the caret at of row. They are
// paired from the start of the line, so the end of one bold phrase and the start
// of the next one are not taken for a pair.
func enclosingPair(row string, at int, marker string) (open, shut int, ok bool) {
	ch, n := marker[0], len(marker)

	// An empty pair just put in.
	if strings.HasSuffix(row[:at], marker) && strings.HasPrefix(row[at:], marker) &&
		(at == n || row[at-n-1] != ch) && (at+n == len(row) || row[at+n] != ch) {
		return at - n, at, true
	}

	open = -1
	for i := 0; i < len(row); {
		if row[i] == '\\' {
			i += 2
			continue
		}
		if row[i] != ch {
			i++
			continue
		}
		start, end := i, i
		for end < len(row) && row[end] == ch {
			end++
		}
		i = end
		// *** is bold and italic together.
		if run := end - start; run != n && (run != 3 || ch != '*' && ch != '_') {
			continue
		}

		before, _ := utf8.DecodeLastRuneInString(row[:start])
		after, _ := utf8.DecodeRuneInString(row[end:])
		// Underscores inside a word, as in snake_case, are plain text.
		canShut := ch == '`' || start > 0 && !unicode.IsSpace(before) && (ch != '_' || end == len(row) || !isWord(after))
		canOpen := ch == '`' || end < len(row) && !unicode.IsSpace(after) && (ch != '_' || start == 0 || !isWord(before))
		if open >= 0 && canShut {
			if at >= open+n && at <= end-n {
				return open, end - n, true
			}
			open = -1
		} else if open < 0 && canOpen {
			open = start
		}
	}

	return 0, 0, false
}

// toggleCode makes code of the selection: a block when it has several lines.
func toggleCode(st *editor.State) {
	if strings.Contains(st.SelectedText(), "\n") {
		wrapBlock(st, "```", "```")
		return
	}
	toggleInline(st, markCode)
}

var (
	headingMark = regexp.MustCompile(`^#{1,6}(?:[ \t]+|$)`)
	taskMark    = regexp.MustCompile(`^(\s*)[-*+] \[[ xX]\] `)
	bulletMark  = regexp.MustCompile(`^(\s*)[-*+] `)
	numberMark  = regexp.MustCompile(`^(\s*)\d+[.)] `)
	quoteMark   = regexp.MustCompile(`^()> ?`)
	indentation = regexp.MustCompile(`^\s*`)
)

// toggleHeading makes the selected lines headings of level, or plain text when
// they all are that already.
func toggleHeading(st *editor.State, level int) {
	mark := strings.Repeat("#", level) + " "
	editLines(st, func(rows []string) {
		off := true
		for _, row := range rows {
			off = off && (row == "" || strings.HasPrefix(row, mark))
		}
		off = off && strings.Join(rows, "") != ""
		for i, row := range rows {
			if row == "" && len(rows) > 1 {
				continue
			}
			rows[i] = row[len(headingMark.FindString(row)):]
			if !off {
				rows[i] = mark + rows[i]
			}
		}
	})
}

func toggleBullets(st *editor.State) { toggleList(st, bulletMark, func(int) string { return "- " }) }
func toggleTasks(st *editor.State)   { toggleList(st, taskMark, func(int) string { return "- [ ] " }) }
func toggleQuote(st *editor.State)   { toggleList(st, quoteMark, func(int) string { return "> " }) }
func toggleNumbers(st *editor.State) {
	toggleList(st, numberMark, func(i int) string { return strconv.Itoa(i+1) + ". " })
}

// toggleList puts a mark before each of the selected lines, in place of that of
// another kind of list, or takes it away when they all have it.
func toggleList(st *editor.State, mark *regexp.Regexp, text func(i int) string) {
	has := func(row string) bool {
		return mark.MatchString(row) && (mark != bulletMark || !taskMark.MatchString(row))
	}
	editLines(st, func(rows []string) {
		off := strings.Join(rows, "") != ""
		for _, row := range rows {
			off = off && (row == "" || has(row))
		}
		n := 0
		for i, row := range rows {
			if row == "" && len(rows) > 1 && mark != quoteMark {
				continue
			}
			if off {
				rows[i] = mark.ReplaceAllString(row, "$1")
				continue
			}
			if mark == quoteMark {
				rows[i] = text(n) + row
				continue
			}
			for _, old := range []*regexp.Regexp{taskMark, bulletMark, numberMark} {
				if old.MatchString(row) {
					row = old.ReplaceAllString(row, "$1")
					break
				}
			}
			in := len(indentation.FindString(row))
			rows[i] = row[:in] + text(n) + row[in:]
			n++
		}
	})
}

// editLines has change rewrite the lines that the selection is on, and selects
// them, or keeps the caret in its place of the line.
func editLines(st *editor.State, change func(rows []string)) {
	text, sel := st.Buffer.Snapshot(), st.Selection()
	first, last := text.LineOf(sel.Start()), text.LineOf(sel.End())
	// A selection of whole lines ends at the start of the next one.
	if last > first && sel.End() == text.LineStart(last) {
		last--
	}
	from, to := text.LineStart(first), text.LineEnd(last)
	old := text.Slice(from, to)
	rows := strings.Split(old, "\n")
	change(rows)
	now := strings.Join(rows, "\n")
	if now == old {
		return
	}

	start, end := from, from+len(now)
	if sel.Empty() {
		start = max(from, min(end, sel.Head+len(now)-len(old)))
		end = start
	}
	edit(st, start, end, editor.Edit{Start: from, End: to, Text: now})
}

// insertLink makes a link of the selection or the word at the caret, and selects
// what the user is to write next.
func insertLink(st *editor.State) { insertAddress(st, "[", "text") }

func insertImage(st *editor.State) { insertAddress(st, "![", "alt") }

func insertAddress(st *editor.State, open, empty string) {
	text, sel := st.Buffer.Snapshot(), st.Selection()
	start, end := sel.Start(), sel.End()
	if start == end {
		line := text.LineOf(start)
		from := text.LineStart(line)
		left, right := wordAround(text.Line(line), start-from)
		if left < right {
			start, end = from+left, from+right
		}
	}
	if label := text.Slice(start, end); label != "" {
		at := start + len(open) + len(label) + len("](")
		edit(st, at, at+len("url"), editor.Edit{Start: start, End: end, Text: open + label + "](url)"})
		return
	}
	at := start + len(open)
	edit(st, at, at+len(empty), put(start, open+empty+"](url)"))
}

// wrapBlock puts the selected lines between the lines open and shut.
func wrapBlock(st *editor.State, open, shut string) {
	text, sel := st.Buffer.Snapshot(), st.Selection()
	if sel.Empty() {
		insertBlock(st, open+"\n\n"+shut, len(open)+1, len(open)+1)
		return
	}
	from, to := text.LineStart(text.LineOf(sel.Start())), text.LineEnd(text.LineOf(sel.End()))
	if sel.End() > sel.Start() && sel.End() == text.LineStart(text.LineOf(sel.End())) {
		to = sel.End() - 1
	}
	start := from + len(open) + 1
	edit(st, start, start+to-from, put(from, open+"\n"), put(to, "\n"+shut))
}

// insertBlock puts block on lines of its own after the line of the caret, or in
// its place when that is empty, and selects start to end of block.
func insertBlock(st *editor.State, block string, start, end int) {
	text, sel := st.Buffer.Snapshot(), st.Selection()
	line := text.LineOf(sel.End())
	at := text.LineEnd(line)

	before, after := "", ""
	if strings.TrimSpace(text.Line(line)) != "" {
		before = "\n\n"
	} else if line > 0 && strings.TrimSpace(text.Line(line-1)) != "" {
		before = "\n"
	}
	if line+1 >= text.LineCount() {
		after = "\n"
	} else if strings.TrimSpace(text.Line(line+1)) != "" {
		after = "\n"
	}
	at0 := at + len(before)
	edit(st, at0+start, at0+end, put(at, before+block+after))
}

// snippet is a block with something in it to write over.
type snippet struct{ text, choose string }

func (sn snippet) insert(st *editor.State) {
	start, end := len(sn.text), len(sn.text)
	if i := strings.Index(sn.text, sn.choose); sn.choose != "" && i >= 0 {
		start, end = i, i+len(sn.choose)
	}
	insertBlock(st, sn.text, start, end)
}

var (
	snippetTable     = snippet{"| Header 1 | Header 2 | Header 3 |\n|----------|----------|----------|\n| Cell 1   | Cell 2   | Cell 3   |\n| Cell 4   | Cell 5   | Cell 6   |", "Header 1"}
	snippetRule      = snippet{text: "---"}
	snippetMath      = snippet{"$$\n\\int_{a}^{b} f(x) \\, dx\n$$", "\\int_{a}^{b} f(x) \\, dx"}
	snippetDiagram   = snippet{"```mermaid\ngraph TD\n    A[Start] --> B[Process]\n    B --> C[End]\n```", "Start"}
	snippetFlowchart = snippet{"```mermaid\nflowchart LR\n    A[Start] --> B{Decision}\n    B -->|Yes| C[Do something]\n    B -->|No| D[Do something else]\n    C --> E[End]\n    D --> E\n```", "Start"}
	snippetSequence  = snippet{"```mermaid\nsequenceDiagram\n    Alice->>Bob: Hello Bob\n    Bob-->>Alice: Hi Alice\n```", "Hello Bob"}
	snippetPie       = snippet{"```mermaid\npie title Distribution\n    \"Category A\" : 40\n    \"Category B\" : 35\n    \"Category C\" : 25\n```", "Distribution"}
)
