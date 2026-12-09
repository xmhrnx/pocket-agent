package local

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/local/gguf"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Store manages the models directory and downloads into it.
type Store struct {
	dir string
	// OnChange runs (on any goroutine) whenever downloads progress or
	// the installed set changes.
	OnChange func()

	mu        sync.Mutex
	manifest  map[string]Installed
	downloads map[string]*Download
	// installed caches Installed until the folder or the manifest
	// changes: the UI asks for it every frame.
	installed     []Installed
	installedTime time.Time
	installedOK   bool
	// thinks caches, by file name and size, whether a model's chat
	// template has a thinking block.
	thinks map[string]bool
}

// NewStore opens the models directory dir.
func NewStore(dir string) *Store {
	_ = os.MkdirAll(dir, 0o700)
	s := &Store{dir: dir, manifest: map[string]Installed{}, downloads: map[string]*Download{}}
	if b, err := os.ReadFile(filepath.Join(dir, "manifest.json")); err == nil {
		_ = json.Unmarshal(b, &s.manifest)
	}
	return s
}

// Dir is the models directory.
func (s *Store) Dir() string { return s.dir }

func (s *Store) changed() {
	if s.OnChange != nil {
		s.OnChange()
	}
}

func (s *Store) saveLocked() {
	s.installedOK = false
	b, _ := json.MarshalIndent(s.manifest, "", "  ")
	_ = os.WriteFile(filepath.Join(s.dir, "manifest.json"), b, 0o600)
}

// Installed lists the GGUF files present, newest first.
func (s *Store) Installed() []Installed {
	var mod time.Time
	if fi, err := os.Stat(s.dir); err == nil {
		mod = fi.ModTime()
	}
	s.mu.Lock()
	if s.installedOK && mod.Equal(s.installedTime) {
		out := s.installed
		s.mu.Unlock()
		return out
	}
	s.mu.Unlock()
	entries, _ := os.ReadDir(s.dir)
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Installed
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".gguf") {
			continue
		}
		m, ok := s.manifest[e.Name()]
		if !ok {
			info, err := e.Info()
			if err != nil {
				// Removed since the directory was read.
				continue
			}
			m = Installed{File: e.Name(), Name: prettyName(e.Name()), Size: info.Size(), Added: info.ModTime()}
			if c, ok := CatalogByFile(e.Name()); ok {
				m.Name, m.Context, m.Reasoning, m.Repo = c.Name, c.Context, c.Reasoning, c.Repo
			}
		}
		if !m.Reasoning {
			m.Reasoning = s.thinksLocked(m.File, m.Size)
		}
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Added.After(out[j].Added) })
	s.installed, s.installedTime, s.installedOK = out, mod, true
	return out
}

// thinksLocked reports whether the model in file, size bytes, can think:
// its chat template has a thinking block. Models outside the catalog
// say so only there.
func (s *Store) thinksLocked(file string, size int64) bool {
	key := fmt.Sprintf("%s/%d", file, size)
	if v, ok := s.thinks[key]; ok {
		return v
	}
	tmpl, err := gguf.ChatTemplate(filepath.Join(s.dir, file))
	v := err == nil && gguf.TemplateThinks(tmpl)
	if s.thinks == nil {
		s.thinks = map[string]bool{}
	}
	s.thinks[key] = v
	return v
}

// IsInstalled reports whether file is on disk.
func (s *Store) IsInstalled(file string) bool {
	_, err := os.Stat(filepath.Join(s.dir, file))
	return err == nil
}

// validName reports whether name is a plain file or directory name
// that stays inside the directory it is joined to.
func validName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}

// prettyName turns "Qwen3-1.7B-Q4_K_M.gguf" into "Qwen3 1.7B Q4_K_M".
func prettyName(file string) string {
	n := strings.TrimSuffix(file, filepath.Ext(file))
	n = strings.ReplaceAll(n, "-", " ")
	return n
}

// Delete removes an installed model.
func (s *Store) Delete(file string) error {
	if !validName(file) {
		return errors.New("bad file name")
	}
	err := os.Remove(filepath.Join(s.dir, file))
	s.mu.Lock()
	delete(s.manifest, file)
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
	return err
}

// Downloads snapshots the in-flight downloads.
func (s *Store) Downloads() map[string]Download {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]Download, len(s.downloads))
	for k, d := range s.downloads {
		out[k] = *d
	}
	return out
}

// Cancel stops a download, keeping the partial file for resuming.
func (s *Store) Cancel(file string) {
	s.mu.Lock()
	d := s.downloads[file]
	s.mu.Unlock()
	if d != nil && d.cancel != nil {
		d.cancel()
	}
}
