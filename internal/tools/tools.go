// Package tools holds the tools models can call: web search and fetch,
// a calculator, a JavaScript sandbox, the agent workspace, the plan
// checklist, long-term memory, attachment reading - and tools served
// by MCP servers, adapted in mcp.go.
package tools

import (
	"fmt"
)

// Source is a web page a tool consulted, shown as a citation.
type Source struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet,omitempty"`
}

// PlanItem is one step of an agent's plan.
type PlanItem struct {
	Step   string `json:"step"`
	Status string `json:"status"` // pending, in_progress, completed
}

// Result is a tool's output.
type Result struct {
	// Text goes back to the model.
	Text    string
	IsError bool
	// Sources are pages cited by the result.
	Sources []Source
	// Files lists workspace paths the tool created or changed.
	Files []string
}

// Errorf returns an error result the model sees.
func Errorf(format string, a ...any) Result {
	return Result{Text: fmt.Sprintf(format, a...), IsError: true}
}
