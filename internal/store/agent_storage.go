package store

import (
	"path/filepath"
)

// LoadAgents reads custom agents merged after the built-in ones.
func (s *Store) LoadAgents() []*Agent {
	var custom []*Agent
	_ = readJSON(filepath.Join(s.dir, "agents.json"), &custom)
	out := BuiltinAgents()
	return append(out, custom...)
}

// SaveAgents persists the custom agents of all.
func (s *Store) SaveAgents(all []*Agent) {
	var custom []*Agent
	for _, a := range all {
		if !a.Builtin {
			custom = append(custom, a)
		}
	}
	s.queue(filepath.Join(s.dir, "agents.json"), custom)
}
