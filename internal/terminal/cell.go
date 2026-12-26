package terminal

import (
	"image"
	"image/color"
)

// shapes holds the block characters by which quarters they fill: 1 for upper
// left, 2 for upper right, 4 for lower left and 8 for lower right.
var shapes = [16]string{" ", "▘", "▝", "▀", "▖", "▌", "▞", "▛", "▗", "▚", "▐", "▜", "▄", "▙", "▟", "█"}

const fullBlock = 15

// A cell is one character, which can only show two colors.
type cell struct {
	shape            int
	text, background color.RGBA
}

// newCell finds the character that looks most like the pixels at (x, y).
func newCell(img *image.RGBA, x, y int) cell {
	var quarters [4]rgb
	for i := range quarters {
		left, top := x+i%2, y+i/2*2
		quarters[i] = mean(toRGB(img.RGBAAt(left, top)), toRGB(img.RGBAAt(left, top+1)))
	}

	var best cell
	bestError := -1.0
	// Shapes without the upper left quarter are others with the colors swapped.
	for shape := fullBlock; shape > 0; shape -= 2 {
		filled, empty := make([]rgb, 0, 4), make([]rgb, 0, 4) // no allocation at a fixed size
		for i, quarter := range quarters {
			if shape>>i&1 == 1 {
				filled = append(filled, quarter)
			} else {
				empty = append(empty, quarter)
			}
		}
		text, background := mean(filled...), mean(empty...)
		if e := distance(text, filled) + distance(background, empty); bestError < 0 || e < bestError {
			best, bestError = cell{shape, text.color(), background.color()}, e
		}
	}
	return best
}

type rgb [3]float64

func toRGB(c color.RGBA) rgb { return rgb{float64(c.R), float64(c.G), float64(c.B)} }

func (c rgb) color() color.RGBA {
	return color.RGBA{uint8(c[0] + 0.5), uint8(c[1] + 0.5), uint8(c[2] + 0.5), 255}
}

func mean(colors ...rgb) rgb {
	var sum rgb
	for _, c := range colors {
		sum[0] += c[0]
		sum[1] += c[1]
		sum[2] += c[2]
	}
	n := float64(max(1, len(colors)))
	return rgb{sum[0] / n, sum[1] / n, sum[2] / n}
}

// distance adds up how far the colors are from c, squared.
func distance(c rgb, colors []rgb) float64 {
	sum := 0.0
	for _, other := range colors {
		r, g, b := c[0]-other[0], c[1]-other[1], c[2]-other[2]
		sum += r*r + g*g + b*b
	}
	return sum
}
