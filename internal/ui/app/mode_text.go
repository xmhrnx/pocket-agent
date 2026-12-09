package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/agents"
)

// modeText is the composer's placeholder and mode chip for mode.
func (a *App) modeText(mode store.Mode, agentID string, compact bool) (placeholder, label, icon string) {
	switch mode {
	case store.ModeAgent:
		if ag := a.agentByID(agentID); ag != nil {
			return tr("Give {name} a task", "name", agents.Name(ag)), agents.Name(ag), ag.Icon
		}
		return tr("Message Pocket Agent"), tr("Agent"), "bot"
	case store.ModeResearch:
		return tr("What should I research?"), ifStr(compact, tr("Research"), tr("Deep research")), "telescope"
	default:
		return tr("Message Pocket Agent"), tr("Chat"), "message-square"
	}
}
