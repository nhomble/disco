// Probe is a plugin that shows what it was sent, and crashes on a level of 1.
package main

import (
	"image"
	"image/color"

	"github.com/nhomble/visualizer/viz"
)

type probe struct {
	levels []float64
	frames uint8
}

func (p *probe) Update(levels []float64, _ float64) {
	p.levels = levels
	p.frames++
}

func (p *probe) Draw(img *image.RGBA) {
	if p.levels[0] == 1 {
		panic("too loud")
	}
	img.SetRGBA(img.Rect.Dx()-1, img.Rect.Dy()-1, color.RGBA{R: uint8(p.levels[0] * 100), G: p.frames, A: 255})
}

func main() { viz.Serve(&probe{}) }
