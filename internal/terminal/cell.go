package terminal

import (
	"image"
	"image/color"
)

// shapes holds the block characters by which quarters they fill: 1 for upper
// left, 2 for upper right, 4 for lower left and 8 for lower right.
var shapes = [16]string{" ", "▘", "▝", "▀", "▖", "▌", "▞", "▛", "▗", "▚", "▐", "▜", "▄", "▙", "▟", "█"}

const (
	fullBlock        = 15
	pixelsPerQuarter = cellWidth * cellHeight / 4
)

// A cell is one character, which can only show two colors.
type cell struct {
	shape            int
	text, background color.RGBA
}

// newCell finds the character that looks most like the pixels at (x, y).
func newCell(img *image.RGBA, x, y int) cell {
	var quarters [4]colorSum
	for i := range quarters {
		left, top := x+i%2, y+i/2*2
		quarters[i].add(img.RGBAAt(left, top))
		quarters[i].add(img.RGBAAt(left, top+1))
	}
	total := quarters[0].plus(quarters[1]).plus(quarters[2]).plus(quarters[3])
	best := cell{shape: fullBlock, text: total.mean()}
	if quarters[0] == quarters[1] && quarters[0] == quarters[2] && quarters[0] == quarters[3] {
		return best
	}

	bestScore := total.likeness()
	// Shapes without the upper left quarter are others with the colors swapped.
	for shape := fullBlock - 2; shape > 0; shape -= 2 {
		var filled colorSum
		for i, quarter := range quarters {
			if shape>>i&1 == 1 {
				filled = filled.plus(quarter)
			}
		}
		empty := total.minus(filled)
		if score := filled.likeness() + empty.likeness(); score > bestScore {
			best, bestScore = cell{shape, filled.mean(), empty.mean()}, score
		}
	}
	return best
}

type colorSum struct{ r, g, b, pixels int }

func (s *colorSum) add(c color.RGBA) {
	*s = s.plus(colorSum{int(c.R), int(c.G), int(c.B), 1})
}

func (s colorSum) plus(o colorSum) colorSum {
	return colorSum{s.r + o.r, s.g + o.g, s.b + o.b, s.pixels + o.pixels}
}

func (s colorSum) minus(o colorSum) colorSum {
	return colorSum{s.r - o.r, s.g - o.g, s.b - o.b, s.pixels - o.pixels}
}

func (s colorSum) mean() color.RGBA {
	round := func(sum int) uint8 { return uint8((sum + s.pixels/2) / s.pixels) }
	return color.RGBA{round(s.r), round(s.g), round(s.b), 255}
}

// likeness is higher the more alike the colors in the sum are. The split of a
// cell with the highest total has the least squared error, because the error is
// the sum of all squares, which no split changes, minus this.
func (s colorSum) likeness() int {
	const divisible = 3 * 4 * pixelsPerQuarter // by any number of quarters, to stay exact
	return (s.r*s.r + s.g*s.g + s.b*s.b) * (divisible / s.pixels)
}
