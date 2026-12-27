// Probe is a plugin that shows what it was sent, crashes on a level of 1 and
// hangs on a level of 0.
package main

import (
	"fmt"
	"image"
	"image/color"
	"os"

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
	fmt.Fprintln(os.Stderr, "drawing")
	switch p.levels[0] {
	case 1:
		panic("too loud")
	case 0:
		select {}
	}
	if n, _ := os.Stdin.Read(make([]byte, 1)); n > 0 {
		panic("read the input of visualizer")
	}
	img.SetRGBA(img.Rect.Dx()-1, img.Rect.Dy()-1, color.RGBA{R: uint8(p.levels[0] * 100), G: p.frames, A: 255})
}

func main() { viz.Serve(&probe{}) }
