package app

import (
	"os"
	"path/filepath"

	"github.com/mehran9675/pocket-agent/internal/store"
)

// workspaceFiles lists a conversation's workspace.
func (a *App) workspaceFiles(c *store.Conversation) []string {
	if c == nil {
		return nil
	}
	dir := filepath.Join(a.st.Dir(), "workspaces", c.ID)
	var out []string
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil //nolint:nilerr // unreadable entries are left out of the listing
		}
		rel, _ := filepath.Rel(dir, p)
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return out
}
