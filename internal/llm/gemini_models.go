package llm

import (
	"context"
	"strings"
)

// Models implements Provider.
func (p *Gemini) Models(ctx context.Context) ([]ModelInfo, error) {
	if p.APIKey == "" {
		return nil, ErrNoAPIKey
	}
	var out struct {
		Models []struct {
			Name                       string   `json:"name"`
			DisplayName                string   `json:"displayName"`
			InputTokenLimit            int      `json:"inputTokenLimit"`
			SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
			Thinking                   bool     `json:"thinking"`
		} `json:"models"`
	}
	if err := getJSON(ctx, "Gemini", p.base()+"/models?pageSize=200", map[string]string{"x-goog-api-key": p.APIKey}, &out); err != nil {
		return nil, err
	}
	var models []ModelInfo
	for _, m := range out.Models {
		ok := false
		for _, g := range m.SupportedGenerationMethods {
			if g == "generateContent" {
				ok = true
			}
		}
		if !ok || strings.Contains(m.Name, "embedding") {
			continue
		}
		models = append(models, ModelInfo{
			ID:            strings.TrimPrefix(m.Name, "models/"),
			Name:          m.DisplayName,
			ContextWindow: m.InputTokenLimit,
			Vision:        true,
			Tools:         true,
			Reasoning:     m.Thinking,
		})
	}
	return models, nil
}
