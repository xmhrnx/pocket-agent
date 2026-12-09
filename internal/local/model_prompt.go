package local

import (
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// prompt formats msgs. With thinking off it uses the convention of
// hybrid models (Qwen3, SmolLM3, ...): /no_think on the last user turn
// and an empty thinking block to start the reply.
func (p *Provider) prompt(msgs []TemplateMessage, thinking llm.Thinking) (string, error) {
	if thinking != llm.ThinkingOff {
		return p.Engine.ApplyTemplate(msgs, true)
	}
	msgs = append([]TemplateMessage(nil), msgs...)
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "user" {
			msgs[i].Content += " /no_think"
			break
		}
	}
	prompt, err := p.Engine.ApplyTemplate(msgs, true)
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(strings.TrimSpace(prompt), "</think>") {
		prompt += "<think>\n\n</think>\n\n"
	}
	return prompt, nil
}
