// Command visualizer-fire is an example plugin: flames fed by the levels.
package main

import (
	"image"
	"image/color"
	"math/rand"

	"github.com/nhomble/visualizer/viz"
)

const pixelsPerFrame = 2 // how fast the flames rise

type fire struct {
	levels        []float64
	heat          []float64
	width, height int
}

func (f *fire) Update(levels []float64, _ float64) {
	f.levels = levels
}

func (f *fire) Draw(img *image.RGBA) {
	if width, height := img.Rect.Dx(), img.Rect.Dy(); width != f.width || height != f.height {
		f.width, f.height = width, height
		f.heat = make([]float64, width*height)
	}
	for range pixelsPerFrame {
		f.burn()
	}
	for i, heat := range f.heat {
		img.SetRGBA(i%f.width, i/f.width, flame(heat))
	}
}

// burn lights the bottom row, then lets every pixel take the heat of one just
// below it, a little cooler and blown sideways at random.
func (f *fire) burn() {
	if len(f.levels) == 0 || f.height == 0 {
		return
	}
	bottom := (f.height - 1) * f.width
	for x := range f.width {
		f.heat[bottom+x] = f.levels[x*len(f.levels)/f.width]
	}
	cooling := 2.4 / float64(f.height)
	for i := range bottom {
		x := min(f.width-1, max(0, i%f.width+rand.Intn(3)-1))
		below := (i/f.width+1)*f.width + x
		f.heat[i] = max(0, f.heat[below]-rand.Float64()*cooling)
	}
}

// flame goes from black through red and yellow to white.
func flame(heat float64) color.RGBA {
	channel := func(from float64) uint8 { return uint8(255 * min(1, max(0, 3*heat-from))) }
	return color.RGBA{channel(0), channel(1), channel(2), 255}
}

func main() { viz.Serve(&fire{}) }
