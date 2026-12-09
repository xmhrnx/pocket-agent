package local

import (
	"time"
)

// Installed describes a model on disk.
type Installed struct {
	File      string    `json:"file"`
	Name      string    `json:"name"`
	Repo      string    `json:"repo,omitempty"`
	Size      int64     `json:"size"`
	Context   int       `json:"context,omitempty"`
	Reasoning bool      `json:"reasoning,omitempty"`
	Added     time.Time `json:"added"`
}
