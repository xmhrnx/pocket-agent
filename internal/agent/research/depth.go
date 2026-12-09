package research

import (
	"github.com/mehran9675/pocket-agent/internal/store"
)

// depthSpec sizes a run: sub-questions planned, search rounds, pages
// read per query and follow-up queries per round. Reflection may end a
// run early only after minRounds and once targetSources pages were
// read.
type depthSpec struct {
	questions, rounds, minRounds, pages, followups, targetSources int
}

func (r *Runner) spec() depthSpec {
	switch r.Depth {
	case store.DepthQuick:
		return depthSpec{questions: 4, rounds: 1, minRounds: 1, pages: 3, followups: 0, targetSources: 8}
	case store.DepthDeep:
		return depthSpec{questions: 8, rounds: 5, minRounds: 3, pages: 5, followups: 6, targetSources: 40}
	default:
		return depthSpec{questions: 6, rounds: 3, minRounds: 2, pages: 4, followups: 4, targetSources: 20}
	}
}
