package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/zkrebbekx/go-mermaid"

	"github.com/FanSoftLab/mdman/locales"
)

const (
	diagramCache = 64
	maxDiagram   = 200_000 // bytes of source
)

var errDiagramBig = &said{locales.ErrDiagramBig}

type diagramKey struct {
	code string
	dark bool
}

// diagram is a Mermaid diagram once drawn: a picture, or what is wrong with it.
type diagram struct {
	drawing
	err error

	large *drawing // for the dialog, while it is open
}

// diagrams draws Mermaid diagrams on goroutines and keeps them. Its methods are
// for the main thread only.
type diagrams struct {
	kept map[diagramKey]*ui.Signal[*diagram]
}

// get returns the signal of a diagram, which is nil until it is drawn.
func (d *diagrams) get(c *ui.Context, key diagramKey) *ui.Signal[*diagram] {
	if sig, ok := d.kept[key]; ok {
		return sig
	}
	if d.kept == nil || len(d.kept) >= diagramCache {
		d.kept = map[diagramKey]*ui.Signal[*diagram]{}
	}
	sig := ui.NewSignal[*diagram](nil)
	d.kept[key] = sig

	go func() {
		svg, err := drawDiagram(key)
		c.Post(func() { sig.Set(&diagram{drawing: drawing{svg: svg}, err: err}) })
	}()

	return sig
}

func drawDiagram(key diagramKey) (*ui.SVG, error) {
	data, err := renderDiagram(key)
	if err != nil {
		return nil, err
	}

	return ui.ParseSVG(data)
}

// renderDiagram returns the SVG of a diagram.
func renderDiagram(key diagramKey) (svg []byte, err error) {
	// The text comes from any file: a mistake in the engine must not take the
	// unsaved document with it.
	defer func() {
		if r := recover(); r != nil {
			svg, err = nil, fmt.Errorf("mermaid: %v", r)
		}
	}()

	if len(key.code) > maxDiagram {
		return nil, errDiagramBig
	}
	theme := mermaid.Default
	if key.dark {
		theme = mermaid.Dark
	}

	return mermaid.Render(key.code, mermaid.WithTheme(theme), mermaid.WithTransparentBackground())
}

var (
	diagramRow   = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, 0))
	diagramError = s.Of(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.Palette.Danger))
	errorColumn  = s.Of(s.Width(s.Fill), s.Gap(6))
)

// view is a hook of markdown.Options.Code.
func (d *diagrams) view(b *markdown.CodeBlockView) {
	c := ui.Current()
	large := ui.NewSignal(false)
	var last *diagram // shown while the next one is drawn, so typing does not flicker

	ui.Dialog(large, func(panel ui.Element) {
		if last != nil && last.svg != nil {
			last.dialog(c, panel)
		}
	})

	ui.Dynamic(func() {
		if b.Open() {
			markdown.DefaultCodeBlock(b)
			return
		}

		now := d.get(c, diagramKey{b.Code(), c.Theme().Dark}).Get()
		if now == nil {
			now = last
		}
		last = now
		switch {
		case now == nil:
			ui.Text(locales.DiagramDrawing).Style(small)
		case now.err != nil:
			ui.Column().Style(errorColumn).Children(func() {
				ui.Text(func() string { return locales.DiagramError(now.err.Error()) }).Style(diagramError)
				markdown.DefaultCodeBlock(b)
			})
		default:
			w, h := now.svg.Size()
			ui.Column().Style(diagramRow).Children(func() {
				now.element(w, h, 0).Label(locales.Diagram).Tooltip(locales.DiagramEnlarge).
					Style(s.Cursor(s.CursorPointer)).OnClick(func() { large.Set(true) })
			})
		}
	})
}

// dialog shows the diagram over the whole window: at its own size or up to three
// times larger, and scrolling when there is less room.
func (d *diagram) dialog(c *ui.Context, panel ui.Element) {
	const margin, padding, bars = 48, 16, 16 // bars is the room of the scrollbars

	// Its pixels take tens of megabytes: they go with the dialog.
	large := &drawing{svg: d.svg}
	d.large = large
	ui.OnCleanup(func() {
		if d.large == large {
			d.large = nil
		}
	})
	panel.Style(s.Padding(padding), s.Overflow(s.ScrollBoth), s.Dynamic(func() s.Attr {
		size := c.Size().Get()
		w, h := size.Width-margin, size.Height-margin

		return s.Of(s.Width(w), s.MaxWidth(w), s.Height(h), s.MaxHeight(h))
	})).Children(func() {
		ui.Dynamic(func() {
			size := c.Size().Get()
			w, h := d.svg.Size()
			const around = margin + 2*padding + bars
			if up := min((size.Width-around)/w, (size.Height-around)/h, 3); up > 1 {
				w, h = w*up, h*up
			}
			ui.Box().Style(s.Width(w), s.Height(h), s.NoShrink(true), s.AlignSelf(s.Center)).Children(func() {
				large.element(w, h, 0).Label(locales.DiagramLarge)
			})
		})
	})
}
