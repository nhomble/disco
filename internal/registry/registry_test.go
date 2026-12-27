package registry

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const program = "pretend program"

// serve starts a registry under a sub path, as a project page would have.
func serve(t *testing.T, versions, sha256 string) string {
	t.Helper()
	files := map[string]string{
		"/plugins/fire/versions.json": versions,
		"/plugins/fire/0.10.0/" + platform + ".json": fmt.Sprintf(
			`{"url": "files/fire", "sha256": %q}`, sha256),
		"/plugins/fire/0.10.0/files/fire": program,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, content)
	}))
	t.Cleanup(server.Close)
	return server.URL + "/plugins"
}

var versions = strings.ReplaceAll(`{"versions": [
	{"version": "0.9.0", "protocol": 1, "platforms": ["HERE"]},
	{"version": "0.10.0", "protocol": 1, "platforms": ["elsewhere", "HERE"]},
	{"version": "0.11.0", "protocol": 1, "platforms": ["elsewhere"]},
	{"version": "0.12.0-beta", "protocol": 1, "platforms": ["HERE"]},
	{"version": "../..", "protocol": 1, "platforms": ["HERE"]},
	{"version": "1.0.0", "protocol": 2, "platforms": ["HERE"]}
]}`, "HERE", platform)

func checksum() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(program))) }

func TestInstallPicksNewestCompatible(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "plugins")
	version, err := Install(t.Context(), serve(t, versions, checksum()), "fire", 1, dir)
	if err != nil || version != "0.10.0" {
		t.Fatalf("got version %q, error %v", version, err)
	}
	path := filepath.Join(dir, programFile("fire"))
	if got, err := os.ReadFile(path); err != nil || string(got) != program {
		t.Errorf("got %q, error %v", got, err)
	}
	if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
		t.Errorf("got %v, error %v", info, err)
	}
}

func TestWrongChecksumKeepsTheOldFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, programFile("fire"))
	if err := os.WriteFile(path, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Install(t.Context(), serve(t, versions, strings.Repeat("0", 64)), "fire", 1, dir)
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("got error %v, want one about the checksum", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "old" {
		t.Errorf("the old file now holds %q", got)
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Errorf("left files behind: %v", files)
	}
}

func TestInstallRefuses(t *testing.T) {
	for _, test := range []struct {
		name, versions, want string
		protocol             uint
	}{
		{"../fire", versions, "not a plugin name", 1},
		{"water", versions, "404", 1},
		{"fire", versions, "speaks protocol 3", 3},
		{"fire", `{"versions": [], "padding": "` + strings.Repeat("9", maxJSON) + `"}`, "unexpected EOF", 1},
		{"fire", `<html>`, "versions.json", 1},
	} {
		dir := t.TempDir()
		_, err := Install(t.Context(), serve(t, test.versions, checksum()), test.name, test.protocol, dir)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: got error %v, want %q", test.name, err, test.want)
		}
		if files, _ := os.ReadDir(dir); len(files) != 0 {
			t.Errorf("%s: left files behind: %v", test.name, files)
		}
	}
}

func TestInterruptedInstallLeavesNothing(t *testing.T) {
	ctx, interrupt := context.WithCancel(t.Context())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path.Base(r.URL.Path) {
		case "versions.json":
			fmt.Fprintf(w, `{"versions": [{"version": "1.0.0", "protocol": 1, "platforms": [%q]}]}`, platform)
		case platform + ".json":
			fmt.Fprint(w, `{"url": "program"}`)
		default:
			fmt.Fprint(w, program)
			w.(http.Flusher).Flush()
			interrupt()
			<-r.Context().Done()
		}
	}))
	defer server.Close()
	dir := t.TempDir()
	if _, err := Install(ctx, server.URL, "fire", 1, dir); !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v", err)
	}
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Errorf("left files behind: %v", files)
	}
}
