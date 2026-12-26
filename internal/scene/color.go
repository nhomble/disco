// Package scene draws moving pictures from a list of levels.
package scene

import (
	"image/color"
	"math"
)

func rgb(hex uint32) color.RGBA {
	return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 255}
}

// blend picks the color at position 0..1 along evenly spaced stops.
func blend(stops []color.RGBA, position float64) color.RGBA {
	at := position * float64(len(stops)-1)
	i := min(int(at), len(stops)-2)
	from, to, share := stops[i], stops[i+1], at-float64(i)
	mix := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*share))
	}
	return color.RGBA{mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), 255}
}

func dim(c color.RGBA, brightness float64) color.RGBA {
	return blend([]color.RGBA{{A: 255}, c}, brightness)
}
