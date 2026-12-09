package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2"
)

func (a *App) agentByID(id string) *store.Agent {
	for _, ag := range a.agents {
		if ag.ID == id {
			return ag
		}
	}
	return nil
}

func (a *App) isRunning(c *store.Conversation) bool {
	if c == nil {
		return false
	}
	_, ok := a.runs[c.ID]
	return ok
}

func (a *App) copyText(s string) {
	a.win.SetClipboard(s)
	a.toast(giode.ToastSuccess, tr("Copied"))
}
