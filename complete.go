package main

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FanSoftLab/mdman/locales"
)

var editorFont = editor.Font{Size: 14}

// bindings are where the keys of the editor differ from its own: find and replace,
// and the keys that are the window's.
var bindings = []editor.Binding{
	{Mods: ui.Cmd, Key: ui.KeyH, Command: editor.FindReplace},
	{Mods: ui.Cmd, Key: ui.KeyO, Command: editor.NoCommand},
	{Mods: ui.Cmd, Key: ui.KeyN, Command: editor.NoCommand},
	{Mods: ui.Cmd, Key: ui.KeyP, Command: editor.NoCommand},
	{Mods: ui.Cmd, Key: ui.KeyS, Command: editor.NoCommand},
	{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS, Command: editor.NoCommand},
	{Mods: ui.Cmd, Key: ui.KeyT, Command: editor.NoCommand},
	{Mods: ui.Cmd, Key: ui.KeyW, Command: editor.NoCommand},
}

// markBefore is what the completions take the place of: signs of Markdown or a
// word, up to the caret.
var markBefore = regexp.MustCompile("(?:[#*\\-`>$\\[!|~ ]*[#*\\-`>$\\[!|~]|[\\pL\\pN_]+)$")

// complete answers Ctrl+Space with pieces of Markdown. Words typed bring no list:
// in prose it would be in the way.
func (d *doc) complete(r editor.CompletionRequest) {
	if !r.Explicit {
		return
	}
	text := d.editor.Buffer.Snapshot()
	line := text.LineOf(r.Offset)
	before := text.Slice(text.LineStart(line), r.Offset)
	start := r.Offset - len(markBefore.FindString(before))

	var items []editor.Completion
	for level, mark := 1, "# "; level <= 6; level, mark = level+1, "#"+mark {
		items = append(items, editor.Completion{Label: mark + "…", Detail: locales.HeadingLevel(level), Insert: mark})
	}
	for _, it := range []struct {
		text string
		name func() string
	}{
		{"- ", locales.BulletList}, {"1. ", locales.NumberedList}, {"- [ ] ", locales.TaskList}, {"- [x] ", locales.CompletionDone},
		{"**bold**", locales.Bold}, {"_italic_", locales.Italic}, {"~~strikethrough~~", locales.Strikethrough}, {"`code`", locales.InlineCode},
		{"[text](url)", locales.Link}, {"![alt](url)", locales.Image}, {"> ", locales.Blockquote}, {"---", locales.HorizontalRule},
		{"```\n\n```", locales.CodeBlock}, {snippetDiagram.text, locales.BasicDiagram}, {"$x = y$", locales.InlineMath},
		{"$$\n\n$$", locales.MathBlock}, {snippetTable.text, locales.Table},
	} {
		label, _, more := strings.Cut(it.text, "\n")
		if more || strings.HasSuffix(label, " ") {
			label += "…"
		}
		items = append(items, editor.Completion{Label: label, Detail: it.name(), Insert: it.text, FilterText: it.text + " " + it.name()})
	}
	d.editor.ShowCompletions(start, items)
}
