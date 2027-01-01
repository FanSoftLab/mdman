package main

import (
	"context"
	_ "embed"
	"regexp"
	"strings"
	"sync"

	"github.com/caelyreth/untie"
	"github.com/caelyreth/untie/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// STIX Two Math, under the SIL Open Font License: fonts/OFL.txt.
//
//go:embed fonts/STIXTwoMath-Regular.ttf
var mathFont []byte

// mathRenderer takes a quarter of a second to make, so a document without
// formulas does not wait for it.
var mathRenderer = sync.OnceValues(func() (*untie.Renderer, error) {
	font, err := untie.LoadMathFont(mathFont)
	if err != nil {
		return nil, err
	}

	return untie.NewRenderer(font, untie.RendererOptions{DefaultStyle: untie.Style{Size: 16}})
})

const (
	displayScale = 1.2 // of display math to the text around it
	mathCache    = 512
)

type formulaKey struct {
	tex  string
	mode untie.Mode
	size float32
}

// formulas keeps the formulas laid out. It is for the main thread only.
type formulas struct {
	boxes map[formulaKey]*untie.Box
}

// box lays tex out, and returns nil when it has a mistake.
func (f *formulas) box(tex string, mode untie.Mode, size float32) *untie.Box {
	key := formulaKey{tex, mode, size}
	if box, ok := f.boxes[key]; ok {
		return box
	}
	if f.boxes == nil || len(f.boxes) >= mathCache {
		f.boxes = map[formulaKey]*untie.Box{}
	}
	f.boxes[key] = layoutMath(tex, mode, size)

	return f.boxes[key]
}

var mathToken = regexp.MustCompile(`\\(?:begin|end)\{([a-zA-Z]+\*?)\}|\\.|&`)

// spaceCases puts a quad between the columns of cases, as LaTeX does: the engine
// leaves no room there.
func spaceCases(tex string) string {
	if !strings.Contains(tex, "cases}") {
		return tex
	}
	var in []string // the environments open
	return mathToken.ReplaceAllStringFunc(tex, func(t string) string {
		switch {
		case strings.HasPrefix(t, `\begin{`):
			in = append(in, t[len(`\begin{`):len(t)-1])
		case strings.HasPrefix(t, `\end{`) && len(in) > 0:
			in = in[:len(in)-1]
		case t == "&" && len(in) > 0 && (in[len(in)-1] == "cases" || in[len(in)-1] == "rcases"):
			return `&\quad `
		}

		return t
	})
}

// mathLock keeps the renderer to one goroutine at a time: the window and the
// printing share it.
var mathLock sync.Mutex

func layoutMath(tex string, mode untie.Mode, size float32) *untie.Box {
	mathLock.Lock()
	defer mathLock.Unlock()
	r, err := mathRenderer()
	if err != nil {
		return nil
	}
	res, err := r.Render(context.Background(), spaceCases(tex), untie.RenderRequest{Mode: mode, Style: untie.Style{Size: size}})
	if err != nil || res == nil || res.Box == nil {
		return nil
	}
	for _, d := range res.Diagnostics {
		if d.Severity == untie.SeverityError {
			return nil
		}
	}

	return res.Box
}

// inline is markdown.Options.InlineMath.
func (f *formulas) inline(tex string, size float32) (markdown.InlineObject, bool) {
	box := f.box(tex, untie.Inline, size)
	if box == nil {
		return markdown.InlineObject{}, false
	}
	b := box.Bounds()

	return markdown.InlineObject{
		Width: b.Width, Height: -b.Y, Depth: b.Y + b.Height,
		Draw: func(p *ui.Painter, r ui.Rect) { drawMath(p, box, r) },
	}, true
}

var (
	mathRow  = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Padding(4, 0))
	badTeX   = s.Of(s.TextColor(s.Palette.Danger), s.Font("monospace"))
	asWide   = s.MaxWidth(s.Percent(100))
	fullWide = s.Width(s.Fill)
)

// display is markdown.Options.Math: a formula on a line of its own.
func (f *formulas) display(tex string) {
	box := f.box(tex, untie.Display, ui.Current().Theme().FontSize*displayScale)
	if box == nil {
		ui.Text(tex).Style(badTeX, fullWide)
		return
	}
	b := box.Bounds()
	ui.Column().Style(mathRow).Children(func() {
		fitted(b.Width, b.Height, 0, func(p *ui.Painter, r ui.Rect) { drawMath(p, box, r) }).Label(tex)
	})
}

// drawMath paints box in r, which has its proportions.
func drawMath(p *ui.Painter, box *untie.Box, r ui.Rect) {
	b := box.Bounds()
	if b.Width <= 0 || b.Height <= 0 {
		return
	}
	scale := min(r.W/b.Width, r.H/b.Height)
	x0, y0 := r.X-b.X*scale, r.Y-b.Y*scale

	var path ui.Path
	_ = render.Walk(box, func(c render.Command) error {
		color := p.Theme().Text
		if c.Paint.HasExplicit {
			e := c.Paint.Explicit
			color = s.RGBA(e.R, e.G, e.B, float32(e.A)/255)
		}
		if c.Kind == render.CommandRule {
			p.Fill(ui.Rect{X: x0 + c.Rect.X*scale, Y: y0 + c.Rect.Y*scale, W: c.Rect.Width * scale, H: c.Rect.Height * scale}, color, 0)
			return nil
		}

		at := func(q untie.Point) (x, y float32) {
			return x0 + (c.At.X+q.X*c.Em)*scale, y0 + (c.At.Y+q.Y*c.Em)*scale
		}
		path.Reset()
		for _, g := range c.Path.Segments {
			x1, y1 := at(g.Points[0])
			x2, y2 := at(g.Points[1])
			x3, y3 := at(g.Points[2])
			switch g.Op {
			case untie.SegMoveTo:
				path.MoveTo(x1, y1)
			case untie.SegLineTo:
				path.LineTo(x1, y1)
			case untie.SegQuadTo:
				path.QuadTo(x1, y1, x2, y2)
			case untie.SegCubeTo:
				path.CubeTo(x1, y1, x2, y2, x3, y3)
			case untie.SegClose:
				path.Close()
			}
		}
		p.FillPath(&path, color)

		return nil
	})
}
