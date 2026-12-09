package app

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/models"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
)

// openModelSheet lets the user pick the model for this chat.
func (a *App) openModelSheet() {
	search := a.input("models/search", tr("Search models"), "")
	search.SetText("")
	for _, p := range a.settings.Providers {
		pre, _ := llm.PresetByID(p.Preset)
		if p.Enabled && len(p.Models) == 0 && (p.APIKey != "" || pre.KeyOptional) {
			a.refreshModels(p)
		}
	}
	picker := &models.Picker{
		Search:          search,
		Settings:        a.settings,
		Refreshing:      a.refresh,
		Current:         a.currentModel,
		Installed:       a.models.Installed,
		EngineAvailable: a.engine.Available,
		EngineSupported: func() bool { return a.runtime.Status().Supported },
		Choose: func(ref store.ModelRef) {
			a.setModel(ref)
			a.closeSheet()
		},
		OpenProviders: func() {
			a.closeSheet()
			a.navigate("settings/providers")
		},
		OpenLibrary: func() {
			a.closeSheet()
			a.navigate("library")
		},
	}
	sh := a.openSheet("models", tr("Choose a model"), func() widgets.El { return picker.View(search.Text()) })
	sh.footer = picker.Footer
}
