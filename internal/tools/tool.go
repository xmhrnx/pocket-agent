package tools

import (
	"context"
	"encoding/json"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// Tool is a callable tool.
type Tool struct {
	Name        string
	Title       string
	Description string
	// Icon names an icon in the app's icon registry.
	Icon   string
	Schema map[string]any
	// Approval marks tools that change things outside the app or run
	// code; they ask the user first unless allowed in settings.
	Approval bool
	// Group buckets tools in settings.
	Group string
	Run   func(ctx context.Context, env *Env, args json.RawMessage) Result
}

// Spec converts t for a model request.
func (t *Tool) Spec() llm.ToolSpec {
	return llm.ToolSpec{Name: t.Name, Description: t.Description, Schema: t.Schema}
}
