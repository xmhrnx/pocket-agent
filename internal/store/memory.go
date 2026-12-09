package store

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
)

// Remember implements tools.Memory.
func (s *Store) Remember(fact string) error {
	fact = strings.TrimSpace(fact)
	if fact == "" {
		return errors.New("empty fact")
	}
	s.memMu.Lock()
	defer s.memMu.Unlock()
	if slices.Contains(s.memory, fact) {
		return nil
	}
	if len(s.memory) >= 200 {
		return errors.New("memory is full - ask the user to remove old memories in Settings")
	}
	s.memory = append(s.memory, fact)
	s.queue(filepath.Join(s.dir, "memory.json"), slices.Clone(s.memory))
	return nil
}

// Forget implements tools.Memory.
func (s *Store) Forget(fact string) bool {
	s.memMu.Lock()
	defer s.memMu.Unlock()
	for i, f := range s.memory {
		if strings.EqualFold(strings.TrimSpace(f), strings.TrimSpace(fact)) {
			s.memory = slices.Delete(s.memory, i, i+1)
			s.queue(filepath.Join(s.dir, "memory.json"), slices.Clone(s.memory))
			return true
		}
	}
	return false
}

// All implements tools.Memory.
func (s *Store) All() []string {
	s.memMu.Lock()
	defer s.memMu.Unlock()
	return slices.Clone(s.memory)
}

// ClearMemory forgets everything.
func (s *Store) ClearMemory() {
	s.memMu.Lock()
	s.memory = nil
	s.memMu.Unlock()
	s.queue(filepath.Join(s.dir, "memory.json"), []string{})
}
