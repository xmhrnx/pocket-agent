package agents

import "github.com/xmhrnx/giode/v2/ui/i18n"

// stepsNote is an agent's step limit for its card, nothing when it has none.
func stepsNote(n int) string {
	if n <= 0 {
		return ""
	}
	return " · " + i18n.N("up to {n} steps", n)
}
