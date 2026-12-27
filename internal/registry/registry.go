// Package registry installs plugins listed in a registry, which is a tree of
// static files:
//
//	NAME/versions.json           {"versions": [{"version": "0.1.0", "protocol": 1, "platforms": ["OS_ARCH"]}]}
//	NAME/VERSION/OS_ARCH.json    {"url": "...", "sha256": "..."}
//
// A url may be relative to the file it is in.
package registry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const (
	maxJSON    = 1 << 20
	maxProgram = 1 << 28
)

var (
	validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	client    = &http.Client{Timeout: 5 * time.Minute}
	platform  = runtime.GOOS + "_" + runtime.GOARCH
)

type release struct {
	Version   string   `json:"version"`
	Protocol  uint     `json:"protocol"`
	Platforms []string `json:"platforms"`
}

type download struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// Program is the file name of the plugin that draws the named scene.
func Program(name string) string {
	if runtime.GOOS == "windows" {
		return "visualizer-" + name + ".exe"
	}
	return "visualizer-" + name
}

// Install puts the newest version of a plugin that speaks the protocol and runs
// on this machine into dir, and returns that version.
func Install(ctx context.Context, base, name string, protocol uint, dir string) (string, error) {
	if !validName.MatchString(name) {
		return "", fmt.Errorf("%q is not a plugin name", name)
	}
	root, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	var index struct {
		Versions []release `json:"versions"`
	}
	if err := getJSON(ctx, root.JoinPath(name, "versions.json"), &index); err != nil {
		return "", err
	}
	version, err := newest(index.Versions, protocol)
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}

	location := root.JoinPath(name, version, platform+".json")
	var file download
	if err := getJSON(ctx, location, &file); err != nil {
		return "", err
	}
	source, err := location.Parse(file.URL)
	if err != nil {
		return "", err
	}
	return version, fetch(ctx, source, file.SHA256, filepath.Join(dir, Program(name)))
}

func newest(releases []release, protocol uint) (string, error) {
	best := ""
	for _, r := range releases {
		v := "v" + r.Version
		usable := semver.IsValid(v) && semver.Prerelease(v) == "" &&
			r.Protocol == protocol && slices.Contains(r.Platforms, platform)
		if usable && semver.Compare(v, "v"+best) > 0 {
			best = r.Version
		}
	}
	if best == "" {
		return "", fmt.Errorf("no version for %s speaks protocol %d", platform, protocol)
	}
	return best, nil
}

// fetch only replaces path once the whole file has arrived and matches.
func fetch(ctx context.Context, source *url.URL, wantSHA256, path string) error {
	body, err := get(ctx, source)
	if err != nil {
		return err
	}
	defer body.Close()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	partial, err := os.CreateTemp(filepath.Dir(path), ".partial-*")
	if err != nil {
		return err
	}
	defer os.Remove(partial.Name())

	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(partial, hash), io.LimitReader(body, maxProgram))
	if err := errors.Join(err, partial.Close()); err != nil {
		return err
	}
	if got := hex.EncodeToString(hash.Sum(nil)); !strings.EqualFold(got, wantSHA256) {
		return fmt.Errorf("%s has checksum %s, but the registry says %s", source, got, wantSHA256)
	}
	if err := os.Chmod(partial.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(partial.Name(), path)
}

func getJSON(ctx context.Context, source *url.URL, into any) error {
	body, err := get(ctx, source)
	if err != nil {
		return err
	}
	defer body.Close()
	if err := json.NewDecoder(io.LimitReader(body, maxJSON)).Decode(into); err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}
	return nil
}

func get(ctx context.Context, source *url.URL) (io.ReadCloser, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("%s: %s", source, response.Status)
	}
	return response.Body, nil
}
