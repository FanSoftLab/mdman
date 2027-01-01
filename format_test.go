package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// apply runs a command on text, in which | marks the caret or the two ends of the
// selection, and returns the result the same way.
func apply(text string, run func(*editor.State)) string {
	first := strings.Index(text, "|")
	text = strings.Replace(text, "|", "", 1)
	last := strings.Index(text, "|")
	if last < 0 {
		last = first
	}
	text = strings.Replace(text, "|", "", 1)

	st := &editor.State{Buffer: editor.NewBuffer(text)}
	st.Select(first, last)
	run(st)

	out, sel := st.Buffer.Snapshot().String(), st.Selection()
	if sel.Empty() {
		return out[:sel.Head] + "|" + out[sel.Head:]
	}

	return out[:sel.Start()] + "|" + out[sel.Start():sel.End()] + "|" + out[sel.End():]
}

func TestInlineFormat(t *testing.T) {
	for _, c := range [][3]string{
		{"", "|", "**|**"}, {"", "**|**", "|"},
		{"", "a |one| b", "a **|one|** b"}, {"", "a **|one|** b", "a |one| b"}, {"", "a |**one**| b", "a |one| b"},
		{"", "wo|rd", "**word**|"}, {"", "сло|во", "**слово**|"}, {"", "a | b", "a **|** b"}, {"", "a,|", "a, **|**"},
		{"", "**one**|", "**one** **|**"}, {"", "|**one**", "**|** **one**"},
		{"", "**on|e**", "on|e"}, {"", "a **one** b **t|wo** c", "a **one** b t|wo c"}, {"", "***bo|th***", "*bo|th*"}, {"", "x **|** y", "x | y"},
		{"_", "an _it|alic_ word", "an it|alic word"}, {"`", "run `co|de` now", "run co|de now"}, {"~~", "~~go|ne~~", "go|ne"},
		{"", "**one** wo|rd **two**", "**one** **word**| **two**"}, {"_", "my_var and wo|rd my_other", "my_var and _word_| my_other"},
		{"_", "моя_змінна сло|во інша_змінна", "моя_змінна _слово_| інша_змінна"}, {"", "2 ** 3 wo|rd 4 ** 5", "2 ** 3 **word**| 4 ** 5"},
		{"", `\*\*a wo|rd\*\*`, `\*\*a **word**|\*\*`}, {"_", "**bo|ld**", "**_bold_|**"},
	} {
		marker := c[0]
		if marker == "" {
			marker = markBold
		}
		if got := apply(c[1], marked(marker)); got != c[2] {
			t.Errorf("%s on %q: %q, want %q", marker, c[1], got, c[2])
		}
	}
}

func TestLineFormat(t *testing.T) {
	heading := func(level int) func(*editor.State) { return func(st *editor.State) { toggleHeading(st, level) } }
	for _, c := range []struct {
		name, text, want string
		run              func(*editor.State)
	}{
		{"heading", "ti|tle", "## ti|tle", heading(2)},
		{"heading off", "## ti|tle", "ti|tle", heading(2)},
		{"another level", "# ti|tle", "### ti|tle", heading(3)},
		{"empty heading", "|", "# |", heading(1)},
		{"bullets", "x\n|a\n\nb|\ny", "x\n|- a\n\n- b|\ny", toggleBullets},
		{"bullets off", "|- a\n- b|", "|a\nb|", toggleBullets},
		{"numbers from bullets", "|- a\n  - b|", "|1. a\n  2. b|", toggleNumbers},
		{"tasks from bullets", "- a|", "- [ ] a|", toggleTasks},
		{"bullets from tasks", "- [x] a|", "- a|", toggleBullets},
		{"tasks off", "- [x] a|", "a|", toggleTasks},
		{"quote", "|a\n\nb|", "|> a\n> \n> b|", toggleQuote},
		{"quote off", "|> a\n> \n> b|", "|a\n\nb|", toggleQuote},
		{"whole lines", "|a\n|b", "|- a|\nb", toggleBullets},
		{"link of a word", "see do|cs", "see [docs](|url|)", insertLink},
		{"link", "see |", "see [|text|](url)", insertLink},
		{"image", "|", "![|alt|](url)", insertImage},
		{"code", "|a\nb|", "```\n|a\nb|\n```", toggleCode},
		{"block", "te|xt\nnext", "text\n\n---|\n\nnext", snippetRule.insert},
		{"block in an empty line", "text\n\n|\n\nnext", "text\n\n---|\n\nnext", snippetRule.insert},
	} {
		if got := apply(c.text, c.run); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestFormatIsOneUndo(t *testing.T) {
	st := &editor.State{Buffer: editor.NewBuffer("one")}
	st.Select(0, 3)
	toggleInline(st, markBold)
	st.Buffer.Undo()
	if got := st.Buffer.Snapshot().String(); got != "one" {
		t.Errorf("after undo: %q", got)
	}
}
