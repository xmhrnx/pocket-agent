package store

// Agent is a reusable agent configuration.
type Agent struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Icon         string   `json:"icon"`
	Color        string   `json:"color"`
	Description  string   `json:"description"`
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools"`
	// Model overrides the conversation's model when set.
	Model    ModelRef `json:"model,omitzero"`
	MaxSteps int      `json:"maxSteps"`
	// TokenBudget caps the tokens one task may use, in thousands; 0
	// uses DefaultTokenBudget.
	TokenBudget int `json:"tokenBudget,omitempty"`
	// AutoApprove runs tools that normally ask first without asking.
	AutoApprove bool     `json:"autoApprove,omitempty"`
	Starters    []string `json:"starters,omitempty"`
	Builtin     bool     `json:"builtin,omitempty"`
}
