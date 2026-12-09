package store

import (
	"encoding/json"
	"path/filepath"
)

// LoadSettings reads the settings, or returns defaults.
func (s *Store) LoadSettings() *Settings {
	st := DefaultSettings()
	if err := readJSON(s.settingsPath(), st); err != nil {
		st = DefaultSettings()
	}
	st.upgrade()
	if st.AutoApprove == nil {
		st.AutoApprove = map[string]bool{}
	}
	if s.vault != nil {
		s.vault.fillKeys(st)
	}
	st.dropPresetAddresses()
	return st
}

func (s *Store) settingsPath() string { return filepath.Join(s.dir, "settings.json") }

// SaveSettings persists st, with its API keys in the credential store
// when UseSecrets enabled it.
func (s *Store) SaveSettings(st *Settings) {
	if s.vault == nil {
		s.queue(s.settingsPath(), st)
		return
	}
	full, err := json.Marshal(st)
	if err != nil {
		return
	}
	stripped, err := json.Marshal(withoutKeys(st))
	if err != nil {
		return
	}
	// The keys and the file go in one step: a flush in between would
	// take the keys without the file.
	s.pendMu.Lock()
	s.keys, s.settingsFull = keysOf(st), full
	s.queueLocked(s.settingsPath(), stripped)
	s.pendMu.Unlock()
	s.kickWriter()
}
