// Command visualizer draws the numbers it reads from stdin.
package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"log"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/nhomble/visualizer/internal/scene"
	"github.com/nhomble/visualizer/internal/terminal"
)

// A Scene turns levels from 0 to 1 into a moving picture.
type Scene interface {
	Update(levels []float64, seconds float64)
	Draw(img *image.RGBA)
}

var (
	sceneNames = []string{"bars", "waterfall", "kaleidoscope"}
	scenes     = []Scene{&scene.Bars{}, &scene.Waterfall{}, &scene.Kaleidoscope{}}
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("visualizer: ")

	name := flag.String("scene", sceneNames[0], strings.Join(sceneNames, ", "))
	fps := flag.Int("fps", 30, "frames drawn per second")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(),
			"usage: producer | visualizer [-scene name] [-fps n]\n\n",
			"Each line of input is one frame of numbers from 0 to 1, separated by spaces.\n",
			"Press space for the next scene and q to quit.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	current := slices.Index(sceneNames, *name)
	switch {
	case flag.NArg() > 0:
		usageError("unexpected argument %q", flag.Arg(0))
	case current < 0:
		usageError("no scene called %q", *name)
	case *fps < 1 || *fps > 120:
		usageError("-fps must be between 1 and 120")
	case term.IsTerminal(int(os.Stdin.Fd())):
		usageError("nothing is piped in")
	}
	if err := run(current, *fps); err != nil {
		log.Fatal(err)
	}
}

func run(current, fps int) error {
	screen, err := terminal.Open()
	if err != nil {
		return err
	}
	defer screen.Close()
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	frames := readFrames(os.Stdin)
	keys := screen.Keys()
	tick := time.NewTicker(time.Second / time.Duration(fps))
	defer tick.Stop()

	var levels []float64
	drawn := time.Now()
	for {
		select {
		case <-stop.Done():
			return nil
		case key := <-keys:
			switch key {
			case 'q', terminal.CtrlC:
				return nil
			case ' ':
				current = (current + 1) % len(scenes)
			}
		case frame, more := <-frames:
			if !more {
				return nil
			}
			if frame.err != nil {
				return frame.err
			}
			levels = frame.levels
		case now := <-tick.C:
			img, err := screen.NewImage()
			if err != nil {
				return err
			}
			scenes[current].Update(levels, now.Sub(drawn).Seconds())
			scenes[current].Draw(img)
			if err := screen.Show(img); err != nil {
				return err
			}
			drawn = now
		}
	}
}

func usageError(format string, args ...any) {
	log.Printf(format, args...)
	flag.Usage()
	os.Exit(2)
}
