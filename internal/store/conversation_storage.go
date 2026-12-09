package store

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadConversations reads every conversation, most recent first.
func (s *Store) LoadConversations() []*Conversation {
	dir := filepath.Join(s.dir, "conversations")
	entries, _ := os.ReadDir(dir)
	var out []*Conversation
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		c := &Conversation{}
		if readJSON(filepath.Join(dir, e.Name()), c) == nil && c.ID != "" {
			// A reply cut off by the app being killed.
			for _, m := range c.Messages {
				for i := range m.Blocks {
					if t := m.Blocks[i].Tool; t != nil && (t.Status == ToolRunning || t.Status == ToolPending) {
						t.Status = ToolCanceled
					}
				}
			}
			out = append(out, c)
		}
	}
	SortConversations(out)
	return out
}

// SortConversations orders pinned first, then by last update.
func SortConversations(cs []*Conversation) {
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].Pinned != cs[j].Pinned {
			return cs[i].Pinned
		}
		return cs[i].Updated.After(cs[j].Updated)
	})
}

// SaveConversation persists c.
func (s *Store) SaveConversation(c *Conversation) {
	s.queue(filepath.Join(s.dir, "conversations", c.ID+".json"), c)
}

// DeleteConversation removes c and its attachments and workspace.
func (s *Store) DeleteConversation(c *Conversation) {
	go func() {
		s.Flush()
		_ = os.Remove(filepath.Join(s.dir, "conversations", c.ID+".json"))
		_ = os.RemoveAll(filepath.Join(s.dir, "workspaces", c.ID))
		for _, m := range c.Messages {
			for _, a := range m.Attachments {
				_ = os.Remove(s.AttachmentPath(a.ID))
				_ = os.Remove(s.AttachmentTextPath(a.ID))
			}
		}
	}()
}

// DeleteAll erases every conversation, attachment and workspace.
func (s *Store) DeleteAll() {
	s.Flush()
	for _, sub := range []string{"conversations", "attachments", "workspaces"} {
		_ = os.RemoveAll(filepath.Join(s.dir, sub))
		_ = os.MkdirAll(filepath.Join(s.dir, sub), 0o700)
	}
}
