package local

import (
	"context"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// Models implements llm.Provider: the downloaded models.
func (p *Provider) Models(context.Context) ([]llm.ModelInfo, error) {
	var out []llm.ModelInfo
	for _, m := range p.Store.Installed() {
		out = append(out, llm.ModelInfo{ID: m.File, Name: m.Name, Tools: true, Reasoning: m.Reasoning, ContextWindow: m.Context})
	}
	return out, nil
}
