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
	cellWidth, cellHeight = 2, 4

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
// A character cell is twice as tall as it is wide, so 2 by 4 pixels are square.
func (s *Screen) NewImage() (*image.RGBA, error) {
	columns, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return nil, err
	}
	return image.NewRGBA(image.Rect(0, 0, columns*cellWidth, rows*cellHeight)), nil
}

func (s *Screen) Show(img *image.RGBA) error {
	_, err := os.Stdout.Write(encode(img))
	return err
}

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
	for row := range img.Rect.Dy() / cellHeight {
		out = append(out, "\033["+strconv.Itoa(row+1)+";1H"...)
		var text, background color.RGBA
		for column := range img.Rect.Dx() / cellWidth {
			c := newCell(img, column*cellWidth, row*cellHeight)
			if column == 0 || c.text != text {
				setColor("38", c.text)
				text = c.text
			}
			if column == 0 || c.shape != fullBlock && c.background != background {
				setColor("48", c.background)
				background = c.background
			}
			out = append(out, shapes[c.shape]...)
		}
	}
	return out
}
