package app

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
)

// providerTitle names the provider page for id.
func (a *App) providerTitle(id string) string {
	if p := a.settings.Provider(id); p != nil {
		return p.Name
	}
	if pre, ok := llm.PresetByID(id); ok {
		return pre.Name
	}
	return tr("Provider")
}
