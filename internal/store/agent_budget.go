package store

// DefaultTokenBudget is the tokens, in thousands, a task may use before
// pausing.
const DefaultTokenBudget = 500

// Budget is the agent's token budget in tokens.
func (a *Agent) Budget() int {
	if a == nil || a.TokenBudget <= 0 {
		return DefaultTokenBudget * 1000
	}
	return a.TokenBudget * 1000
}
