// Command disco draws the numbers it reads from stdin.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/nhomble/disco"
	"github.com/nhomble/disco/internal/remote"
	"github.com/nhomble/disco/internal/scene"
	"github.com/nhomble/disco/internal/terminal"
)

var (
	sceneNames = []string{"bars", "waterfall", "kaleidoscope"}
	scenes     = []disco.Scene{&scene.Bars{}, &scene.Waterfall{}, &scene.Kaleidoscope{}}
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("disco: ")

	name := flag.String("scene", sceneNames[0], strings.Join(sceneNames, ", ")+", or NAME to run disco-NAME from the PATH")
	fps := flag.Int("fps", 30, "frames drawn per second")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(),
			"usage: producer | disco [-scene name] [-fps n]\n",
			"       disco install plugin\n\n",
			"Each line of input is one frame of numbers from 0 to 1, separated by spaces.\n",
			"Press space for the next scene and q to quit.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.Arg(0) == "install" {
		if flag.NArg() != 2 {
			usageError("install needs the name of one plugin")
		}
		if err := install(flag.Arg(1)); err != nil {
			log.Fatal(err)
		}
		return
	}

	switch {
	case flag.NArg() > 0:
		usageError("unexpected argument %q", flag.Arg(0))
	case *fps < 1 || *fps > 120:
		usageError("-fps must be between 1 and 120")
	case term.IsTerminal(int(os.Stdin.Fd())):
		usageError("nothing is piped in")
	}
	if err := run(*name, *fps); err != nil {
		log.Fatal(err)
	}
}

func run(name string, fps int) error {
	current := slices.Index(sceneNames, name)
	if current < 0 {
		program, err := findPlugin(name)
		if err != nil {
			return err
		}
		plugin, err := remote.Open(program)
		if err != nil {
			return err
		}
		defer plugin.Close()
		current = len(scenes)
		scenes = append(scenes, plugin)
	}

	screen, err := terminal.Open()
	if err != nil {
		return err
	}
	defer screen.Close()
	// Not SIGHUP: restoring a terminal that has closed can suspend us forever.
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
			if err := showNext(screen, scenes[current], levels, now.Sub(drawn).Seconds()); err != nil {
				return err
			}
			drawn = now
		}
	}
}

func showNext(screen *terminal.Screen, s disco.Scene, levels []float64, seconds float64) error {
	img, err := screen.NewImage()
	if err != nil {
		return err
	}
	s.Update(levels, seconds)
	s.Draw(img)
	if plugin, ok := s.(*remote.Scene); ok && plugin.Err() != nil {
		return plugin.Err()
	}
	return screen.Show(img)
}

func usageError(format string, args ...any) {
	log.Printf(format, args...)
	flag.Usage()
	os.Exit(2)
}
