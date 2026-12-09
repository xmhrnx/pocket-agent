package store

import (
	"encoding/json"
	"time"
)

func (s *Store) queue(path string, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.pendMu.Lock()
	s.queueLocked(path, data)
	s.pendMu.Unlock()
	s.kickWriter()
}

// queueLocked holds data to write to path; pendMu must be held.
func (s *Store) queueLocked(path string, data []byte) {
	if _, ok := s.pending[path]; !ok {
		s.idle.Add(1)
	}
	s.pending[path] = data
}

func (s *Store) kickWriter() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func (s *Store) writer() {
	for range s.kick {
		// Coalesce bursts (a streaming reply saves often).
		time.Sleep(150 * time.Millisecond)
		s.flushPending()
	}
}

func (s *Store) flushPending() {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.pendMu.Lock()
	batch := s.pending
	s.pending = map[string][]byte{}
	keys, full := s.keys, s.settingsFull
	s.keys, s.settingsFull = nil, nil
	s.pendMu.Unlock()
	// SaveSettings queues settings.json with the keys, so the fallback
	// replaces a pending write rather than adding one.
	if _, ok := batch[s.settingsPath()]; ok && keys != nil && !s.vault.write(keys) {
		batch[s.settingsPath()] = full
	}
	for path, data := range batch {
		_ = writeFile(path, data)
		s.idle.Done()
	}
}

// Flush writes everything queued and waits for it - call it when the
// app goes to the background.
func (s *Store) Flush() {
	s.flushPending()
	s.idle.Wait()
}
