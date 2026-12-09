package models

import (
	"fmt"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/format"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// modelRowFunc builds a picker row for a model.
type modelRowFunc func(ref store.ModelRef, name, sub string, badges ...widgets.El) widgets.El

// pickerPreview is how many of a provider's models the picker lists
// before "See all".
const pickerPreview = 6

// Matches reports whether any of s contains the lower-case query q.
func Matches(q string, s ...string) bool {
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
		sub += fmt.Sprintf(i18n.T("%s context"), format.CompactNumber(m.ContextWindow))
	}
	return sub
}

func modelName(m llm.ModelInfo) string {
	if m.Name != "" {
		return m.Name
	}
	return m.ID
}
