package local

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// Runtime manages the on-device engine library: on Android and
// desktops it is downloaded from the app's releases, verified,
// installed under dir and updated when a new build is published; on
// iOS and in Google Play builds it is part of the app.
type Runtime struct {
	dir         string
	manifestURL string
	client      *http.Client

	// OnChange runs (on any goroutine) whenever the status changes.
	OnChange func()

	mu      sync.Mutex
	local   string
	current installedEngine
	latest  *ManifestFile
	st      RuntimeStatus
	cancel  context.CancelFunc
	// installing is set while Install runs, which spans the manifest
	// check before Downloading is set.
	installing bool
}

// NewRuntime opens the engine directory dir. manifestURL "" uses
// DefaultManifestURL.
func NewRuntime(dir, manifestURL string) *Runtime {
	if manifestURL == "" {
		manifestURL = DefaultManifestURL
	}
	r := &Runtime{
		dir: dir, manifestURL: manifestURL,
		client: &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: time.Minute}},
	}
	r.st.Builtin = builtinEngine
	r.st.Supported = builtinEngine || downloadable()
	if b, err := os.ReadFile(filepath.Join(dir, "current.json")); err == nil && json.Unmarshal(b, &r.current) == nil {
		if !validName(r.current.Version) || !validName(r.current.File) {
			r.current = installedEngine{}
		} else if _, err := os.Stat(filepath.Join(dir, r.current.Version, r.current.File)); err == nil {
			r.st.Installed = r.current.Version
		} else {
			r.current = installedEngine{}
		}
	}
	return r
}

// UseLocal runs the engine library at path - one built with
// scripts/build-engine.sh - instead of downloading one.
func (r *Runtime) UseLocal(path string) {
	r.mu.Lock()
	r.local = path
	r.mu.Unlock()
	r.update(func(s *RuntimeStatus) { s.Supported, s.Installed = true, "local" })
}

// downloadable reports whether this platform runs a downloaded engine.
// iOS doesn't allow it.
func downloadable() bool {
	switch runtime.GOOS {
	case "android":
		return runtime.GOARCH == "arm64"
	case "linux", "darwin":
		return true
	}
	return false
}

// libraryName is the engine file name on this platform.
func libraryName() string {
	if runtime.GOOS == "darwin" {
		return "libpocketllama.dylib"
	}
	return "libpocketllama.so"
}

// Status returns a snapshot of the engine's state.
func (r *Runtime) Status() RuntimeStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.st
}

// Ready reports whether a model can be loaded.
func (r *Runtime) Ready() bool {
	s := r.Status()
	return s.Builtin || s.Installed != ""
}

// Problem explains why Ready is false.
func (r *Runtime) Problem() string {
	s := r.Status()
	switch {
	case s.Builtin || s.Installed != "":
		return ""
	case !s.Supported:
		return "This build can't run models on the device. Use a cloud model or Ollama / LM Studio on your network."
	case s.Downloading:
		return "The on-device engine is downloading."
	default:
		return "The on-device engine isn't installed yet. Download it to run models on this device."
	}
}

// LibraryPath is the installed engine library, "" if none (or when
// it's linked in).
func (r *Runtime) LibraryPath() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.local != "" {
		return r.local
	}
	if builtinEngine {
		return packagedLibrary()
	}
	if r.current.Version == "" {
		return ""
	}
	return filepath.Join(r.dir, r.current.Version, r.current.File)
}

func (r *Runtime) setLoaded(version string) {
	r.update(func(s *RuntimeStatus) { s.Loaded = version })
}

func (r *Runtime) update(fn func(s *RuntimeStatus)) {
	r.mu.Lock()
	fn(&r.st)
	r.mu.Unlock()
	if r.OnChange != nil {
		r.OnChange()
	}
}
