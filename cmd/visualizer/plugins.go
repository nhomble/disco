package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/nhomble/visualizer/internal/registry"
	"github.com/nhomble/visualizer/internal/remote"
)

const registryVariable = "VISUALIZER_REGISTRY"

func install(name string) error {
	base := os.Getenv(registryVariable)
	if base == "" {
		return errors.New("set " + registryVariable + " to the address of a registry")
	}
	dir, err := ownDir()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	version, err := registry.Install(ctx, base, name, remote.ProtocolVersion, dir)
	if err != nil {
		return err
	}
	fmt.Printf("installed %s %s in %s\n", name, version, dir)
	return nil
}

// findPlugin looks where install puts plugins, then on the PATH.
func findPlugin(name string) (string, error) {
	if dir, err := ownDir(); err == nil {
		if program, err := exec.LookPath(filepath.Join(dir, "visualizer-"+name)); err == nil {
			return program, nil
		}
	}
	program, err := exec.LookPath("visualizer-" + name)
	if err != nil {
		return "", fmt.Errorf("no scene called %q, and no visualizer-%s on the PATH", name, name)
	}
	return program, nil
}

// ownDir is the folder that visualizer itself is in.
func ownDir() (string, error) {
	self, err := os.Executable()
	return filepath.Dir(self), err
}
