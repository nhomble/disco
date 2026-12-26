package terminal

import (
	"image"
	"image/color"
	"math/rand"
	"testing"
)

var (
	black = color.RGBA{A: 255}
	red   = color.RGBA{R: 255, A: 255}
	blue  = color.RGBA{B: 255, A: 255}
)

// paint fills the quarters of one cell, in the order of the bits in shapes.
func paint(img *image.RGBA, column int, quarters [4]color.RGBA) {
	for i, c := range quarters {
		img.SetRGBA(column*cellWidth+i%2, i/2*2, c)
		img.SetRGBA(column*cellWidth+i%2, i/2*2+1, c)
	}
}

func TestEncode(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3*cellWidth, cellHeight))
	paint(img, 0, [4]color.RGBA{red, red, black, black})
	paint(img, 1, [4]color.RGBA{red, red, red, red})
	paint(img, 2, [4]color.RGBA{red, blue, blue, red})
	want := "\033[1;1H" +
		"\033[38;2;255;0;0m\033[48;2;0;0;0m▀" +
		"█" + // neither color changed
		"\033[48;2;0;0;255m▚"
	if got := string(encode(img)); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestCellShowsAnyTwoColorsExactly(t *testing.T) {
	for shape := range shapes {
		var quarters [4]color.RGBA
		for i := range quarters {
			quarters[i] = blue
			if shape>>i&1 == 1 {
				quarters[i] = red
			}
		}
		img := image.NewRGBA(image.Rect(0, 0, cellWidth, cellHeight))
		paint(img, 0, quarters)
		c := newCell(img, 0, 0)
		for i, want := range quarters {
			got := c.background
			if c.shape>>i&1 == 1 {
				got = c.text
			}
			if got != want {
				t.Errorf("shape %d, quarter %d: got %v, want %v", shape, i, got, want)
			}
		}
	}
}

func BenchmarkEncode(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, 200*cellWidth, 60*cellHeight))
	rand.New(rand.NewSource(1)).Read(img.Pix)
	for b.Loop() {
		encode(img)
	}
}
