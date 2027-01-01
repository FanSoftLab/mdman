package main

import (
	"image/color"
	"math"

	"github.com/egoist/mygo/ui"
)

// maxDrawing is the most pixels of a drawing. Larger ones are drawn smaller, and
// scaled up.
const maxDrawing = 24_000_000

// drawing paints an SVG from pixels made on a goroutine. The painter's own way
// draws the shapes while the window waits, which takes tens of milliseconds for a
// diagram. It is for the main thread only.
type drawing struct {
	svg    *ui.SVG
	pixels *ui.Bitmap
	w, h   int // of pixels
	busy   bool
	wait   []func() // to run once the pixels are there
}

// element makes a box of w by h showing the drawing, smaller where there is less
// room.
func (d *drawing) element(w, h, share float32) ui.Element {
	c := ui.Current()
	var el ui.Element
	el = fitted(w, h, share, func(p *ui.Painter, r ui.Rect) {
		d.make(c, p, r, func() {
			if el.Valid() {
				el.Repaint()
			}
		})
		if d.pixels != nil {
			p.Image(d.pixels, d.onGrid(p, r), ui.Contain)
		}
	})

	return el
}

// onGrid moves r to whole pixels of the display, where the drawing was made for
// just that many: between them its text blurs.
func (d *drawing) onGrid(p *ui.Painter, r ui.Rect) ui.Rect {
	scale := p.Scale()
	w, h := float32(d.w)/scale, float32(d.h)/scale
	if w < r.W || w > r.W+1/scale || h < r.H || h > r.H+1/scale {
		return r
	}
	snap := func(v float32) float32 { return float32(math.Round(float64(v*scale))) / scale }

	return ui.Rect{X: snap(r.X), Y: snap(r.Y), W: w, H: h}
}

// make has the pixels made for r, unless they are there, and runs done after.
func (d *drawing) make(c *ui.Context, p *ui.Painter, r ui.Rect, done func()) {
	scale := float64(p.Scale())
	if area := float64(r.W) * float64(r.H) * scale * scale; area > maxDrawing {
		scale *= math.Sqrt(maxDrawing / area)
	}
	w, h := int(math.Ceil(float64(r.W)*scale)), int(math.Ceil(float64(r.H)*scale))
	if w <= 0 || h <= 0 || w == d.w && h == d.h {
		return
	}
	// Another element may show the same drawing, or take the place of the one that
	// asked for it: all of them wait.
	d.wait = append(d.wait, done)
	if d.busy {
		return
	}

	d.busy = true
	svg := d.svg.WithDark(p.Theme().Dark)
	go func() {
		img := svg.Image(w, h, color.Black)
		c.Post(func() {
			d.pixels, d.w, d.h, d.busy = ui.NewBitmap(img), w, h, false
			waited := d.wait
			d.wait = nil
			for _, done := range waited {
				done()
			}
		})
	}()
}
