package local

import (
	"os"
	"path/filepath"
)

// prune removes engine versions other than keep and the one running.
func (r *Runtime) prune(keep, running string) {
	entries, _ := os.ReadDir(r.dir)
	for _, e := range entries {
		if e.IsDir() && e.Name() != keep && e.Name() != running {
			_ = os.RemoveAll(filepath.Join(r.dir, e.Name()))
		}
	}
}

// Remove uninstalls the engine; a running one keeps working until the
// app restarts.
func (r *Runtime) Remove() error {
	r.mu.Lock()
	r.current = installedEngine{}
	r.mu.Unlock()
	if err := os.Remove(filepath.Join(r.dir, "current.json")); err != nil && !os.IsNotExist(err) {
		return err
	}
	r.update(func(s *RuntimeStatus) { s.Installed = "" })
	r.prune("", r.Status().Loaded)
	return nil
}
