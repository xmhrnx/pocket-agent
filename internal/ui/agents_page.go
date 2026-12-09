package ui

// stepsNote is an agent's step limit for its card, nothing when it has none.
func stepsNote(n int) string {
	if n <= 0 {
		return ""
	}
	return " · " + trn("up to {n} steps", n)
}
