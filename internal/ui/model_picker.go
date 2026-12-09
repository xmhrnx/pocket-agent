package ui

import (
	"fmt"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
)

// openModelSheet lets the user pick the model for this chat.
func (a *App) openModelSheet() {
	search := a.input("models/search", tr("Search models"), "")
	search.SetText("")
	a.pickerProvider = ""
	for _, p := range a.settings.Providers {
		pre, _ := llm.PresetByID(p.Preset)
		if p.Enabled && len(p.Models) == 0 && (p.APIKey != "" || pre.KeyOptional) {
			a.refreshModels(p)
		}
	}
	sh := a.openSheet("models", tr("Choose a model"), func() widgets.El { return a.modelList(search.Text()) })
	sh.footer = a.modelPickerFooter
}

// modelRowFunc builds a picker row for a model.
type modelRowFunc func(ref store.ModelRef, name, sub string, badges ...widgets.El) widgets.El

// pickerPreview is how many of a provider's models the picker lists
// before "See all".
const pickerPreview = 6

// matchesAny reports whether any of s contains the lower-case query q.
func matchesAny(q string, s ...string) bool {
	if q == "" {
		return true
	}
	for _, x := range s {
		if strings.Contains(strings.ToLower(x), q) {
			return true
		}
	}
	return false
}

// modelSubtitle is a model's ID, when its name differs, and context size.
func modelSubtitle(m llm.ModelInfo, name string) string {
	sub := m.ID
	if sub == name {
		sub = ""
	}
	if m.ContextWindow > 0 {
		if sub != "" {
			sub += " · "
		}
		sub += fmt.Sprintf(tr("%s context"), compactNum(m.ContextWindow))
	}
	return sub
}
