package scene

import (
	"image"
	"image/color"
	"math"
	"testing"
)

type scene interface {
	Update(levels []float64, seconds float64)
	Draw(img *image.RGBA)
}

func draw(s scene, width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	s.Draw(img)
	return img
}

func TestScenesSurviveAnySizeAndInput(t *testing.T) {
	for _, s := range []scene{&Bars{}, &Waterfall{}, &Kaleidoscope{}} {
		for _, levels := range [][]float64{nil, {1}, {0, 0.5, 1}, make([]float64, 500), {1, 1}} {
			s.Update(levels, 0.03)
			for _, size := range []image.Point{{0, 0}, {1, 2}, {7, 4}, {200, 100}} {
				draw(s, size.X, size.Y)
			}
		}
	}
}

func TestBarHeightFollowsLevel(t *testing.T) {
	bars := &Bars{}
	bars.Update([]float64{0, 0.5, 1}, 0)
	img := draw(bars, 30, 100)
	for bar, want := range []int{0, 50, 100} {
		lit := 0
		for y := range 100 {
			if img.RGBAAt(bar*10+4, y).A != 0 {
				lit++
			}
		}
		if lit < want-1 || lit > want+1 {
			t.Errorf("bar %d is %d pixels tall, want %d", bar, lit, want)
		}
	}
}

func TestCapsHangThenFall(t *testing.T) {
	bars := &Bars{}
	bars.Update([]float64{1}, 0)
	bars.Update([]float64{0}, 1)
	if got, want := bars.caps[0], 1-capFallPerSecond; got != want {
		t.Errorf("cap at %v after a second, want %v", got, want)
	}
}

func TestWaterfallNewestAtBottom(t *testing.T) {
	waterfall := &Waterfall{}
	waterfall.Update([]float64{0}, 0)
	waterfall.Update([]float64{1}, 0)
	img := draw(waterfall, 1, 2)
	if top, bottom := img.RGBAAt(0, 0), img.RGBAAt(0, 1); top != glow[0] || bottom != glow[len(glow)-1] {
		t.Errorf("top %v, bottom %v", top, bottom)
	}
}

func TestFoldMirrorsWedges(t *testing.T) {
	const wedge = 2 * math.Pi / wedges
	wantU, wantV := fold(math.Cos(0.1), math.Sin(0.1))
	for i := range wedges {
		for _, angle := range []float64{float64(i)*wedge + 0.1, float64(i)*wedge - 0.1} {
			u, v := fold(math.Cos(angle), math.Sin(angle))
			if math.Hypot(u-wantU, v-wantV) > 1e-9 {
				t.Errorf("angle %.2f folds to (%.3f, %.3f), want (%.3f, %.3f)", angle, u, v, wantU, wantV)
			}
		}
	}
}

func TestWaterfallForgetsOnlyTheOldest(t *testing.T) {
	waterfall := &Waterfall{}
	for range maxHistory + 5 {
		waterfall.Update([]float64{1}, 0)
	}
	if len(waterfall.history) != maxHistory {
		t.Errorf("kept %d rows, want %d", len(waterfall.history), maxHistory)
	}
}

func TestKaleidoscopeIsMirrored(t *testing.T) {
	k := &Kaleidoscope{}
	for range 50 {
		k.Update([]float64{0.2, 0.8}, 0.03)
	}
	const width, height = 80, 60
	img := draw(k, width, height)
	colors := map[color.RGBA]bool{}
	for y := range height {
		for x := range width {
			c := img.RGBAAt(x, y)
			colors[c] = true
			for _, mirrored := range []color.RGBA{img.RGBAAt(width-1-x, y), img.RGBAAt(x, height-1-y)} {
				if !close(c, mirrored) {
					t.Fatalf("(%d,%d) is %v but its mirror is %v", x, y, c, mirrored)
				}
			}
		}
	}
	if len(colors) < 100 {
		t.Errorf("only %d colors", len(colors))
	}
}

// close allows for rounding.
func close(a, b color.RGBA) bool {
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 1 }
	return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B)
}
