// Package terminal shows images on the whole terminal and reads single keys.
package terminal

import (
	"errors"
	"image"
	"image/color"
	"os"
	"runtime"
	"strconv"

	"golang.org/x/term"
)

const (
	CtrlC = 3 // raw mode delivers it as a key instead of a signal

	enter = "\033[?1049h\033[?25l" // separate screen, hidden cursor
	leave = "\033[0m\033[?25h\033[?1049l"
)

type Screen struct {
	keyboard *os.File
	restore  *term.State
}

// Open takes over the terminal until Close.
func Open() (*Screen, error) {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return nil, errors.New("the output is not a terminal")
	}
	// Stdin carries the levels, so keys must come from the terminal itself.
	name := "/dev/tty"
	if runtime.GOOS == "windows" {
		name = "CONIN$"
	}
	keyboard, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	restore, err := term.MakeRaw(int(keyboard.Fd()))
	if err != nil {
		keyboard.Close()
		return nil, err
	}
	os.Stdout.WriteString(enter)
	return &Screen{keyboard, restore}, nil
}

func (s *Screen) Close() {
	os.Stdout.WriteString(leave)
	term.Restore(int(s.keyboard.Fd()), s.restore)
	s.keyboard.Close()
}

func (s *Screen) Keys() <-chan byte {
	keys := make(chan byte)
	go func() {
		key := make([]byte, 1)
		for {
			if _, err := s.keyboard.Read(key); err != nil {
				return
			}
			keys <- key[0]
		}
	}()
	return keys
}

// NewImage returns a black image that fills the terminal at its current size.
// Each character cell holds two pixels, one above the other.
func (s *Screen) NewImage() (*image.RGBA, error) {
	columns, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return nil, err
	}
	return image.NewRGBA(image.Rect(0, 0, columns, rows*2)), nil
}

func (s *Screen) Show(img *image.RGBA) error {
	_, err := os.Stdout.Write(encode(img))
	return err
}

// encode draws upper half blocks: the text color is the top pixel and the
// background is the bottom one.
func encode(img *image.RGBA) []byte {
	var out []byte
	setColor := func(layer string, c color.RGBA) {
		out = append(out, "\033["+layer+";2;"...)
		out = strconv.AppendUint(out, uint64(c.R), 10)
		out = append(out, ';')
		out = strconv.AppendUint(out, uint64(c.G), 10)
		out = append(out, ';')
		out = strconv.AppendUint(out, uint64(c.B), 10)
		out = append(out, 'm')
	}
	for row := range img.Rect.Dy() / 2 {
		out = append(out, "\033["+strconv.Itoa(row+1)+";1H"...)
		var top, bottom color.RGBA
		for x := range img.Rect.Dx() {
			nextTop, nextBottom := img.RGBAAt(x, 2*row), img.RGBAAt(x, 2*row+1)
			if x == 0 || nextTop != top {
				setColor("38", nextTop)
			}
			if x == 0 || nextBottom != bottom {
				setColor("48", nextBottom)
			}
			top, bottom = nextTop, nextBottom
			out = append(out, "▀"...)
		}
	}
	return out
}
