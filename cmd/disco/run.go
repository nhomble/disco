package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/nhomble/disco"
	"github.com/nhomble/disco/internal/remote"
	"github.com/nhomble/disco/internal/scene"
	"github.com/nhomble/disco/internal/terminal"
)

var (
	sceneNames = []string{"bars", "waterfall", "kaleidoscope"}
	scenes     = []disco.Scene{&scene.Bars{}, &scene.Waterfall{}, &scene.Kaleidoscope{}}
)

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

// findPlugin looks where install puts plugins, then on the PATH.
func findPlugin(name string) (string, error) {
	if dir, err := ownDir(); err == nil {
		if program, err := exec.LookPath(filepath.Join(dir, "disco-"+name)); err == nil {
			return program, nil
		}
	}
	program, err := exec.LookPath("disco-" + name)
	if err != nil {
		return "", fmt.Errorf("no scene called %q, and no disco-%s on the PATH", name, name)
	}
	return program, nil
}
