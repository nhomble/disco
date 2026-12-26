package remote

import (
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func openProbe(t testing.TB) *Scene {
	t.Helper()
	program := filepath.Join(t.TempDir(), "visualizer-probe.exe") // Windows needs the suffix
	if out, err := exec.Command("go", "build", "-o", program, "./testdata/probe").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	s, err := Open(program)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestSceneInAnotherProcess(t *testing.T) {
	s := openProbe(t)
	for frame := uint8(1); frame <= 3; frame++ {
		img := image.NewRGBA(image.Rect(0, 0, 9, 5))
		s.Update([]float64{0.5}, 0.03)
		s.Draw(img)
		if got, want := img.RGBAAt(8, 4), (color.RGBA{R: 50, G: frame, A: 255}); got != want || s.Err() != nil {
			t.Fatalf("frame %d: got %v, error %v, want %v", frame, got, s.Err(), want)
		}
	}
}

func TestCrashIsExplained(t *testing.T) {
	s := openProbe(t)
	s.Update([]float64{1}, 0.03)
	s.Draw(image.NewRGBA(image.Rect(0, 0, 9, 5)))
	if s.Err() == nil || !strings.Contains(s.Err().Error(), "too loud") {
		t.Errorf("got error %v, want the reason for the crash", s.Err())
	}
}

func TestOpenRejectsOtherPrograms(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, program := range []string{self + "-missing", "/bin/echo"} {
		if s, err := Open(program); err == nil {
			s.Close()
			t.Errorf("%s was accepted as a plugin", program)
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	s := openProbe(b)
	img := image.NewRGBA(image.Rect(0, 0, 200, 120))
	for b.Loop() {
		s.Update([]float64{0.5}, 0.03)
		s.Draw(img)
	}
}
