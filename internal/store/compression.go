package store

// Compression configures summarizing long contexts.
type Compression struct {
	Enabled bool `json:"enabled"`
	// CloudLimit is the context size, in thousands of tokens, past
	// which earlier messages are summarized for cloud models.
	CloudLimit int `json:"cloudLimit"`
	// LocalLimit is the same for on-device models; 0 is automatic: a
	// share of the loaded model's context window.
	LocalLimit int `json:"localLimit,omitempty"`
}

// DefaultCloudLimit is the cloud limit, in thousands of tokens, new
// installs start with.
const DefaultCloudLimit = 128

// Cloud is the cloud limit in tokens.
func (c Compression) Cloud() int {
	if c.CloudLimit <= 0 {
		return DefaultCloudLimit * 1000
	}
	return c.CloudLimit * 1000
}

// Local is the on-device limit in tokens for a model with a context
// window of window tokens (0 when unknown). It never passes 60% of the
// window, which leaves room for the reply.
func (c Compression) Local(window int) int {
	auto := window * 6 / 10
	n := c.LocalLimit * 1000
	switch {
	case window <= 0:
		return max(n, 4000)
	case n <= 0 || n > auto:
		return auto
	}
	return n
}
