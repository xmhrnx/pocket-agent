package app

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

// modelThinks reports whether ref is a reasoning model whose thinking
// the app can turn down or off.
func (a *App) modelThinks(ref store.ModelRef) bool {
	if ref.IsZero() {
		return false
	}
	if ref.Provider == store.LocalProviderID {
		for _, m := range a.models.Installed() {
			if m.File == ref.Model {
				return m.Reasoning
			}
		}
		return false
	}
	p := a.settings.Provider(ref.Provider)
	if p == nil {
		return false
	}
	pre, _ := llm.PresetByID(p.Preset)
	if !llm.CanControlThinking(pre.Kind, pre) {
		return false
	}
	for _, list := range [][]llm.ModelInfo{pre.Models, p.Models} {
		for _, m := range list {
			if m.ID == ref.Model && m.Reasoning {
				return true
			}
		}
	}
	return llm.LooksLikeReasoning(ref.Model)
}

// thinking is the level for the open chat, or for the next one.
func (a *App) thinking() llm.Thinking {
	if a.current != nil {
		return a.current.Thinking
	}
	return a.settings.Thinking
}
