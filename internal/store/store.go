package store

import (
	"os"
	"path/filepath"
	"sync"
)

// Store persists the app's data under one directory:
//
//	settings.json, agents.json, memory.json
//	conversations/<id>.json
//	attachments/<id>, attachments/<id>.txt
//	workspaces/<conversation id>/...
//	models/*.gguf
type Store struct {
	dir string

	writeMu sync.Mutex
	// pending holds the latest serialized state per file, written by
	// the writer goroutine; later saves replace earlier ones.
	pendMu  sync.Mutex
	pending map[string][]byte
	kick    chan struct{}
	idle    sync.WaitGroup

	memMu  sync.Mutex
	memory []string

	// vault holds API keys when the credential store works; keys and
	// settingsFull (settings.json with the keys, the fallback) are
	// written with the pending batch.
	vault        *secretVault
	keys         map[string]string
	settingsFull []byte
}

// Open opens (creating) the data directory.
func Open(dir string) (*Store, error) {
	for _, sub := range []string{"conversations", "attachments", "workspaces", "models"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			return nil, err
		}
	}
	s := &Store{dir: dir, pending: map[string][]byte{}, kick: make(chan struct{}, 1)}
	_ = readJSON(filepath.Join(dir, "memory.json"), &s.memory)
	go s.writer()
	return s, nil
}

// Dir is the data directory.
func (s *Store) Dir() string { return s.dir }

// ModelsDir holds downloaded models.
func (s *Store) ModelsDir() string { return filepath.Join(s.dir, "models") }

// Workspace returns (creating) a conversation's agent workspace.
func (s *Store) Workspace(convID string) string {
	d := filepath.Join(s.dir, "workspaces", convID)
	_ = os.MkdirAll(d, 0o700)
	return d
}

// AttachmentPath is where an attachment's bytes live.
func (s *Store) AttachmentPath(id string) string { return filepath.Join(s.dir, "attachments", id) }

// AttachmentTextPath is where a document's extracted text lives.
func (s *Store) AttachmentTextPath(id string) string {
	return filepath.Join(s.dir, "attachments", id+".txt")
}
