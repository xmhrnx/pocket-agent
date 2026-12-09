package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
)

// inspectorRelevant reports whether the current chat has agent or
// research detail worth a side panel.
func (a *App) inspectorRelevant() bool {
	c := a.current
	return c != nil && (c.Mode == store.ModeAgent || c.Mode == store.ModeResearch) && len(c.Messages) > 0
}

// fileList is a conversation's workspace listing as of a version of it.
type fileList struct {
	convID  string
	version int
	running bool
	files   []string
}

// inspectorFiles lists c's workspace for the inspector. The listing is
// read again only when the conversation changes, not on every frame.
func (a *App) inspectorFiles(c *store.Conversation, running bool) []string {
	l := &a.inspectorList
	if l.convID != c.ID || l.version != c.Version || l.running != running {
		*l = fileList{convID: c.ID, version: c.Version, running: running, files: a.workspaceFiles(c)}
	}
	return l.files
}
