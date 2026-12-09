package store

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
)

// ModelRef names a model on a configured provider.
type ModelRef struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// IsZero reports whether no model is set.
func (r ModelRef) IsZero() bool { return r.Provider == "" || r.Model == "" }

// LocalProviderID is the provider ID of the on-device engine.
const LocalProviderID = "local"

// ProviderConfig is a provider the user set up.
type ProviderConfig struct {
	ID      string `json:"id"`
	Preset  string `json:"preset"`
	Name    string `json:"name"`
	BaseURL string `json:"baseURL,omitempty"`
	APIKey  string `json:"apiKey,omitempty"`
	Enabled bool   `json:"enabled"`
	// Models caches the provider's model list.
	Models []llm.ModelInfo `json:"models,omitempty"`
	// Pinned are model IDs shown first in the picker.
	Pinned []string `json:"pinned,omitempty"`
}
