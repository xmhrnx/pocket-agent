package local

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
)

// thinkingBudget is how many tokens an on-device model may think for
// at level t; 0 means no limit. llama.cpp has no effort setting, so the
// thinking is cut off and the model made to answer instead.
func thinkingBudget(t llm.Thinking) int {
	switch t {
	case llm.ThinkingLow:
		return 256
	case llm.ThinkingMedium:
		return 1024
	default:
		return 0
	}
}
