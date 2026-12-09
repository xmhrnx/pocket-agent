package agent

import (
	"context"
	"fmt"
	"math"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// keepToolResults is how many of the latest tool results are sent in
// full; older ones are trimmed.
const keepToolResults = 4

// progress is the note after each step's tool results.
func (r *Run) progress(steps, maxSteps, used int) string {
	note := fmt.Sprintf("\n\n[Progress: step %d", steps)
	share := 0.0
	if maxSteps < math.MaxInt {
		note += fmt.Sprintf(" of %d", maxSteps)
		share = float64(steps) / float64(maxSteps)
	}
	if r.TokenBudget > 0 {
		note += fmt.Sprintf(", about %dk of %dk tokens used", (used+500)/1000, r.TokenBudget/1000)
		share = max(share, float64(used)/float64(r.TokenBudget))
	}
	switch {
	case share >= 0.85:
		note += ". Nearly out: no more research - write up your answer now from what you have."
	case share >= 0.6:
		note += ". Start wrapping up: no new lines of inquiry; finish the remaining plan steps with what you have."
	}
	return note + "]"
}

// compress condenses the run's steps before the latest into notes added
// to the task's message. Each step resends everything before it, so
// this keeps long runs from growing without bound. It reports the
// tokens the summary took and whether it changed msgs.
func (r *Run) compress(ctx context.Context, msgs []llm.Message, start int) ([]llm.Message, int, bool) {
	// Keep the latest step - the last assistant turn and its results.
	cut := -1
	for i := len(msgs) - 1; i >= start; i-- {
		if msgs[i].Role == llm.RoleAssistant {
			cut = i
			break
		}
	}
	task := start - 1
	if cut-start < 2 || task < 0 || msgs[task].Role != llm.RoleUser {
		return msgs, 0, false
	}
	sum, u, err := Summarize(ctx, r.Provider, r.Model, r.Prompts.Get(PromptSummary), "", msgs[task:cut], llm.ThinkingAuto)
	if err != nil {
		return msgs, 0, false
	}
	t := msgs[task]
	if r.taskParts == nil {
		r.taskParts = t.Parts
	}
	t.Parts = append(append([]llm.Part(nil), r.taskParts...), llm.TextPart("\n\n[Your earlier steps on this task were condensed to save context. Your notes so far:]\n"+sum))
	out := append(append(append([]llm.Message(nil), msgs[:task]...), t), msgs[cut:]...)
	return out, u.InputTokens + u.OutputTokens, true
}
