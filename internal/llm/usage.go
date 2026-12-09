package llm

// Usage counts tokens.
type Usage struct {
	InputTokens  int
	OutputTokens int
	// GenMillis is the time spent streaming the output, from the first
	// token on.
	GenMillis int64 `json:",omitempty"`
}

// Add sums two usages.
func (u Usage) Add(o Usage) Usage {
	return Usage{InputTokens: u.InputTokens + o.InputTokens, OutputTokens: u.OutputTokens + o.OutputTokens, GenMillis: u.GenMillis + o.GenMillis}
}

// TokensPerSecond is the output speed, 0 when unknown.
func (u Usage) TokensPerSecond() float64 {
	if u.GenMillis < 200 || u.OutputTokens == 0 {
		return 0
	}
	return float64(u.OutputTokens) / (float64(u.GenMillis) / 1000)
}
