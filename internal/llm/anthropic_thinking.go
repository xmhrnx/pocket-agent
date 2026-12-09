package llm

import (
	"strings"
)

// adaptiveThinking reports whether model takes thinking {type: "adaptive"}:
// the 4.6 generation onwards. Older models (Haiku 4.5, Sonnet 4.5, ...)
// are left on their defaults.
func adaptiveThinking(model string) bool {
	for _, old := range []string{"claude-3", "-4-5", "-4-1", "-4-0", "claude-opus-4-2", "claude-sonnet-4-2"} {
		if strings.Contains(model, old) {
			return false
		}
	}
	return strings.HasPrefix(model, "claude-")
}

// refusalFallback reports whether model accepts the server-side
// refusal fallback, which re-serves a declined request on a model the
// API picks by refusal category.
func refusalFallback(model string) bool {
	switch model {
	case "claude-fable-5-1", "claude-opus-5-5", "claude-opus-5", "claude-sonnet-5-5":
		return true
	}
	return false
}
