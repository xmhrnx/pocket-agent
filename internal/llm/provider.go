package llm

import (
	"context"
)

// ModelInfo describes a model a provider offers.
type ModelInfo struct {
	ID   string
	Name string
	// ContextWindow in tokens, 0 when unknown.
	ContextWindow int
	Vision        bool
	Tools         bool
	Reasoning     bool
}

// Provider is a model backend.
type Provider interface {
	// Chat runs req, calling onEvent for every streaming update on the
	// calling goroutine, and returns the assembled response.
	Chat(ctx context.Context, req Request, onEvent func(Event)) (*Response, error)
	// Models lists the models the backend offers.
	Models(ctx context.Context) ([]ModelInfo, error)
}
