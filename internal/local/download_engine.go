package local

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func (r *Runtime) download(ctx context.Context, f *ManifestFile, version string) error {
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("couldn't download the engine - check your internet connection and try again")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("engine download failed: HTTP %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(r.dir, "download-*")
	if err != nil {
		return err
	}
	// Removes the partial file; after the rename there is none.
	defer func() { _ = os.Remove(tmp.Name()) }()
	h := sha256.New()
	var done int64
	last := time.Now()
	buf := make([]byte, 128<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				_ = tmp.Close()
				return fmt.Errorf("couldn't save the engine (is the device full?): %w", werr)
			}
			h.Write(buf[:n])
			done += int64(n)
		}
		if now := time.Now(); now.Sub(last) > 300*time.Millisecond {
			last = now
			r.update(func(s *RuntimeStatus) { s.Done = done })
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = tmp.Close()
			return rerr
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if f.Size > 0 && done != f.Size {
		return fmt.Errorf("the engine download was incomplete (%d of %d bytes)", done, f.Size)
	}
	if sum := hex.EncodeToString(h.Sum(nil)); sum != f.SHA256 {
		return errors.New("the downloaded engine failed its integrity check - try again")
	}

	vdir := filepath.Join(r.dir, version)
	if err := os.MkdirAll(vdir, 0o700); err != nil {
		return err
	}
	lib := filepath.Join(vdir, libraryName())
	_ = os.Chmod(lib, 0o600)
	if err := os.Rename(tmp.Name(), lib); err != nil {
		return err
	}
	// Loaded code must not be writable (Android 14 enforces it).
	if err := os.Chmod(lib, 0o500); err != nil { //nolint:gosec // G302: loaded code needs read and execute, and must not be writable
		return err
	}
	cur := installedEngine{Version: version, File: libraryName(), SHA256: f.SHA256}
	b, _ := json.MarshalIndent(cur, "", "  ")
	if err := os.WriteFile(filepath.Join(r.dir, "current.json.tmp"), b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(r.dir, "current.json.tmp"), filepath.Join(r.dir, "current.json")); err != nil {
		return err
	}
	r.mu.Lock()
	r.current = cur
	loaded := r.st.Loaded
	r.mu.Unlock()
	r.prune(version, loaded)
	return nil
}
