package agent

import (
	"context"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// Complete runs a single tool-less prompt and returns the text - for
// titles, research planning and summaries.
func Complete(ctx context.Context, p llm.Provider, model, system, prompt string, maxTokens int) (string, error) {
	resp, err := TimedChat(ctx, p, llm.Request{
		Model:     model,
		System:    system,
		Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart(prompt)}}},
		MaxTokens: maxTokens,
	}, nil)
	if err != nil {
		return "", err
	}
	if resp.StopReason == llm.StopRefusal {
		return "", ErrRefused
	}
	return resp.Text, nil
}
