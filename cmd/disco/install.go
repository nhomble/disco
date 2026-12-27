package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/nhomble/disco/internal/registry"
	"github.com/nhomble/disco/internal/remote"
)

const defaultRegistry = "https://raw.githubusercontent.com/nhomble/disco-registry/main/public"

func install(name string) error {
	base := cmp.Or(os.Getenv("DISCO_REGISTRY"), defaultRegistry)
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

// ownDir is the folder that disco itself is in.
func ownDir() (string, error) {
	self, err := os.Executable()
	return filepath.Dir(self), err
}
