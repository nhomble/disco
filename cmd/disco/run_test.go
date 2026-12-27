package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindPluginPrefersThePath(t *testing.T) {
	installDir, err := ownDir()
	if err != nil {
		t.Fatal(err)
	}
	pathDir := t.TempDir()
	t.Setenv("PATH", pathDir)
	for _, dir := range []string{installDir, pathDir} {
		want := filepath.Join(dir, "disco-test")
		if err := os.WriteFile(want, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		if got, err := findPlugin("test"); got != want {
			t.Errorf("got %q, error %v, want %q", got, err, want)
		}
	}
}
