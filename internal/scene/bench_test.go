package scene

import (
	"image"
	"testing"
)

func BenchmarkKaleidoscope(b *testing.B) {
	k := &Kaleidoscope{}
	img := image.NewRGBA(image.Rect(0, 0, 400, 240))
	for b.Loop() {
		k.Update([]float64{0.5}, 0.03)
		k.Draw(img)
	}
}
