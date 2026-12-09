package app

import (
	"github.com/mehran9675/pocket-agent/internal/tools"
	"github.com/mehran9675/pocket-agent/internal/ui/conversation"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
)

func (a *App) sourcesRow(id string, sources []tools.Source) widgets.El {
	key := id + "/sources"
	open := a.expanded[key]
	return conversation.Sources(key, sources, open, a.openLink, func() {
		a.expanded[key] = !open
	})
}
