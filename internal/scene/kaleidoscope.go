package scene

import (
	"image"
	"image/color"
	"math"
)

const (
	wedges   = 8
	zoom     = 1.6
	openness = 0.25 // share of the picture left dark
)

// The first color repeats at the end so that the palette loops.
var rainbow = []color.RGBA{
	rgb(0xff0055), rgb(0xff7a00), rgb(0xffe600), rgb(0x3dff6e),
	rgb(0x00e5ff), rgb(0x3d5aff), rgb(0xb400ff), rgb(0xff0055),
}

// Kaleidoscope draws drifting color in mirrored wedges. It moves faster when
// levels are high and pulses when they jump.
type Kaleidoscope struct {
	drift, hue    float64
	energy, pulse float64
}

func (k *Kaleidoscope) Update(levels []float64, seconds float64) {
	energy := mean(levels)
	jump := max(0, energy-k.energy)
	k.energy = energy
	k.pulse = min(1, k.pulse*math.Exp(-5*seconds)+3*jump)
	k.drift += seconds * 0.6 * (1 + 3*k.energy + 2*k.pulse)
	k.hue += seconds * (0.04 + 0.3*k.pulse)
}

func (k *Kaleidoscope) Draw(img *image.RGBA) {
	width, height := float64(img.Rect.Dx()), float64(img.Rect.Dy())
	scale := zoom * (1 - 0.2*k.pulse) * 2 / min(width, height)
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			u, v := fold((float64(x)+0.5-width/2)*scale, (float64(y)+0.5-height/2)*scale)
			img.SetRGBA(x, y, k.colorAt(u, v))
		}
	}
}

// fold maps every point into one half wedge, which is what makes the mirrors.
func fold(x, y float64) (u, v float64) {
	const wedge = 2 * math.Pi / wedges
	fromWedgeStart := math.Mod(math.Atan2(y, x)+2*math.Pi, wedge)
	v, u = math.Sincos(math.Abs(fromWedgeStart - wedge/2))
	distance := math.Hypot(x, y)
	return u * distance, v * distance
}

// colorAt adds up waves that cross at different angles and speeds.
func (k *Kaleidoscope) colorAt(u, v float64) color.RGBA {
	t := k.drift
	shape := math.Sin(u*4-t*0.5)*math.Sin(v*6+t*0.6+1.5) + math.Sin(u*3+v*5+t*0.3)
	brightness := shape/2 - (2*openness - 1)
	if brightness <= 0 {
		return color.RGBA{A: 255}
	}
	waves := math.Sin(u*3+t) + math.Sin(v*5-t*0.7) + math.Sin((u+v)*2.5+t*0.4) + math.Sin(math.Hypot(u, v)*4-t*1.3)
	_, position := math.Modf(waves/4 + k.hue + 1) // +1 keeps it positive
	return dim(blend(rainbow, position), min(1, 0.3+2*brightness))
}

func mean(levels []float64) float64 {
	sum := 0.0
	for _, level := range levels {
		sum += level
	}
	return sum / float64(max(1, len(levels)))
}
