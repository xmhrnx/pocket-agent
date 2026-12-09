package app

import (
	"strconv"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
)

// pageView renders a non-chat route.
func (a *App) pageView(route string, compact bool) widgets.El {
	parts := strings.SplitN(route, "/", 3)
	switch parts[0] {
	case "settings":
		sub := ""
		if len(parts) > 1 {
			sub = strings.Join(parts[1:], "/")
		}
		return a.settingsPage(sub, compact)
	case "agents":
		if len(parts) > 2 && parts[1] == "edit" {
			return a.agentEditor(parts[2], compact)
		}
		return a.agentsPage(compact)
	case "library":
		return a.libraryPage(compact)
	case "file":
		return a.fileViewer(strings.TrimPrefix(route, "file/"), compact)
	case "viewer":
		return a.imageViewer(compact)
	case "terminal":
		switch {
		case len(parts) > 2 && parts[1] == "host":
			return a.hostEditor(parts[2], compact)
		case len(parts) > 2 && parts[1] == "session":
			id, _ := strconv.Atoi(parts[2])
			return a.termView(id, compact)
		}
		return a.terminalPage(compact)
	}
	return a.chat.view(compact)
}
