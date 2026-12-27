package scene

import (
	"image"
	"image/color"
)

const (
	capFallPerSecond = 0.5
	capThickness     = 2
)

var heat = []color.RGBA{rgb(0x00d75f), rgb(0xffe600), rgb(0xff2d2d)}

// Bars draws one bar per level, with a cap that hangs at the recent peak.
type Bars struct {
	levels, caps []float64
}

func (b *Bars) Update(levels []float64, seconds float64) {
	if len(levels) != len(b.caps) {
		b.caps = make([]float64, len(levels))
	}
	b.levels = levels
	for i, level := range levels {
		b.caps[i] = max(level, b.caps[i]-capFallPerSecond*seconds)
	}
}

func (b *Bars) Draw(img *image.RGBA) {
	if len(b.levels) == 0 {
		return
	}
	width := img.Rect.Dx()
	barAt := func(x int) int { return x * len(b.levels) / width }
	roomForGaps := width >= 3*len(b.levels)
	for x := range width {
		bar := barAt(x)
		if roomForGaps && barAt(x+1) != bar {
			continue
		}
		drawBar(img, x, b.levels[bar])
		drawCap(img, x, b.caps[bar])
	}
}

func drawBar(img *image.RGBA, x int, level float64) {
	height := img.Rect.Dy()
	for y := range int(level * float64(height)) {
		img.SetRGBA(x, height-1-y, blend(heat, float64(y)/float64(height)))
	}
}

func drawCap(img *image.RGBA, x int, level float64) {
	height := img.Rect.Dy()
	if hanging := int(level * float64(height/capThickness-1)); hanging > 0 {
		for y := range capThickness {
			img.SetRGBA(x, height-1-hanging*capThickness-y, rgb(0xffffff))
		}
	}
}
