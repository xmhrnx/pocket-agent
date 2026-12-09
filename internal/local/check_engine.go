package local

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"slices"
	"time"
)

// Check fetches the manifest and records the newest build for this
// device.
func (r *Runtime) Check(ctx context.Context) error {
	if builtinEngine || !downloadable() {
		return nil
	}
	r.update(func(s *RuntimeStatus) { s.Checking, s.Err = true, "" })
	f, version, err := r.fetch(ctx)
	r.mu.Lock()
	r.latest = f
	r.mu.Unlock()
	r.update(func(s *RuntimeStatus) {
		s.Checking = false
		if err != nil {
			s.Err = err.Error()
			return
		}
		s.Latest, s.Size = version, f.Size
	})
	return err
}

func (r *Runtime) fetch(ctx context.Context) (*ManifestFile, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.manifestURL, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, "", errors.New("couldn't check for the engine - check your internet connection")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("couldn't check for the engine: HTTP %d", resp.StatusCode)
	}
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&m); err != nil {
		return nil, "", fmt.Errorf("the engine list is malformed: %w", err)
	}
	if m.ABI != engineABI {
		return nil, "", errors.New("the latest engine needs a newer version of Pocket Agent - update the app")
	}
	// The version names the directory the engine is installed in.
	if !validName(m.Version) {
		return nil, "", fmt.Errorf("the engine list names an invalid version %q", m.Version)
	}
	f := pickBuild(m.Files, runtime.GOOS, runtime.GOARCH, cpuVariants())
	if f == nil {
		return nil, "", fmt.Errorf("no engine is published for %s/%s yet", runtime.GOOS, runtime.GOARCH)
	}
	return f, m.Version, nil
}

// pickBuild chooses the build for a platform, preferring variants in
// order.
func pickBuild(files []ManifestFile, goos, goarch string, variants []string) *ManifestFile {
	var best *ManifestFile
	rank := len(variants)
	for i := range files {
		f := &files[i]
		if f.OS != goos || f.Arch != goarch {
			continue
		}
		if k := slices.Index(variants, f.Variant); k >= 0 && k < rank {
			best, rank = f, k
		}
	}
	return best
}
