package scene

import (
	"image"
	"image/color"
)

const maxHistory = 4000 // more rows than any terminal shows

var glow = []color.RGBA{rgb(0x000000), rgb(0x3b0f70), rgb(0xb5367a), rgb(0xfb8861), rgb(0xfcfdbf)}

// Waterfall draws the levels at every update as a row, newest at the bottom.
type Waterfall struct {
	history [][]float64
}

func (w *Waterfall) Update(levels []float64, _ float64) {
	w.history = append(w.history, levels)
	if len(w.history) > maxHistory {
		w.history = w.history[1:]
	}
}

func (w *Waterfall) Draw(img *image.RGBA) {
	width, height := img.Rect.Dx(), img.Rect.Dy()
	for age := range min(height, len(w.history)) {
		levels := w.history[len(w.history)-1-age]
		if len(levels) == 0 {
			continue
		}
		for x := range width {
			img.SetRGBA(x, height-1-age, blend(glow, levels[x*len(levels)/width]))
		}
	}
}
