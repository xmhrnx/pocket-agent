package llm

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go"
)

// Models implements Provider.
func (p *Anthropic) Models(ctx context.Context) ([]ModelInfo, error) {
	if p.APIKey == "" {
		return nil, ErrNoAPIKey
	}
	client := p.client()
	pager := client.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
	var out []ModelInfo
	for pager.Next() {
		m := pager.Current()
		if m.Lifecycle == "retired" {
			continue
		}
		out = append(out, ModelInfo{
			ID:        m.ID,
			Name:      m.DisplayName,
			Vision:    true,
			Tools:     true,
			Reasoning: adaptiveThinking(m.ID),
		})
	}
	if err := pager.Err(); err != nil {
		return nil, anthropicError(err)
	}
	return out, nil
}
