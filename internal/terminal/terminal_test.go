package terminal

import (
	"image"
	"image/color"
	"testing"
)

func TestEncode(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	red, blue := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	img.SetRGBA(0, 0, red)
	img.SetRGBA(1, 0, red)
	img.SetRGBA(1, 1, blue)
	want := "\033[1;1H" +
		"\033[38;2;255;0;0m\033[48;2;0;0;0m▀" +
		"\033[48;2;0;0;255m▀" // the top color did not change
	if got := string(encode(img)); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
