package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/nhomble/visualizer/internal/registry"
	"github.com/nhomble/visualizer/internal/remote"
)

const registryVariable = "VISUALIZER_REGISTRY"

// install puts the plugin next to visualizer itself, a place that is normally
// on the PATH already.
func install(name string) error {
	base := os.Getenv(registryVariable)
	if base == "" {
		return errors.New("set " + registryVariable + " to the address of a registry")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(self)
	version, err := registry.Install(base, name, remote.ProtocolVersion, dir)
	if err != nil {
		return err
	}
	fmt.Printf("installed %s %s in %s\n", name, version, dir)
	return nil
}

func findPlugin(name string) (string, error) {
	program, err := exec.LookPath("visualizer-" + name)
	if err != nil {
		return "", fmt.Errorf("no scene called %q, and no visualizer-%s on the PATH", name, name)
	}
	return program, nil
}
