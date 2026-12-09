package local

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Import copies a GGUF the user picked into the store.
func (s *Store) Import(name string, r io.Reader) (Installed, error) {
	if !strings.HasSuffix(strings.ToLower(name), ".gguf") {
		name += ".gguf"
	}
	name = filepath.Base(name)
	tmp := filepath.Join(s.dir, name+".part")
	f, err := os.Create(tmp)
	if err != nil {
		return Installed{}, err
	}
	head := make([]byte, 4)
	n, _ := io.ReadFull(r, head)
	if n < 4 || string(head) != "GGUF" {
		_ = f.Close()
		_ = os.Remove(tmp)
		return Installed{}, errors.New("that file isn't a GGUF model")
	}
	size, err := io.Copy(f, io.MultiReader(bytes.NewReader(head), r))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return Installed{}, err
	}
	if err := os.Rename(tmp, filepath.Join(s.dir, name)); err != nil {
		return Installed{}, err
	}
	m := Installed{File: name, Name: prettyName(name), Size: size, Added: time.Now()}
	s.mu.Lock()
	s.manifest[name] = m
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
	return m, nil
}
