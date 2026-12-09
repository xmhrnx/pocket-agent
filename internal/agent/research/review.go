package research

import (
	"context"
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/agent"
)

func (r *Runner) reflect(ctx context.Context, goal string, n int) (plan, error) {
	raw, err := r.complete(ctx, r.Prompts.Get(agent.PromptResearchReview),
		fmt.Sprintf(`Goal: %s

Notes so far:
%s

Review these notes critically, as an expert would before publishing. What is still missing, thin, outdated, one-sided or contradictory? Think of primary sources and official data, recent developments, numbers that need confirming, expert or opposing views, and specifics (names, dates, figures) the report will need.
Propose up to %d new web searches that would fill those gaps; don't repeat covered ground. Always propose searches unless the notes are truly comprehensive.
Reply with JSON: {"done": true|false, "queries": [{"question": "...", "query": "..."}]} - "done": true only when the notes already answer every part of the goal in depth.`,
			goal, r.notesText(500), n), 1200)
	if err != nil {
		return plan{}, err
	}
	return parsePlan(raw)
}
