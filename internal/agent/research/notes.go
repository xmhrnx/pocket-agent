package research

import (
	"fmt"
	"strings"
)

func (r *Runner) notesText(maxPer int) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var b strings.Builder
	for _, n := range r.notes {
		t := n.text
		if rr := []rune(t); maxPer > 0 && len(rr) > maxPer {
			t = string(rr[:maxPer]) + "…"
		}
		fmt.Fprintf(&b, "[%d] (for: %s)\n%s\n\n", n.source+1, n.question, t)
	}
	return b.String()
}
