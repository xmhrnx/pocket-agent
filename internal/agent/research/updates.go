package research

import (
	"context"
	"github.com/mehran9675/pocket-agent/internal/agent"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

func (r *Runner) update(fn func(*store.Research)) {
	r.obsMu.Lock()
	defer r.obsMu.Unlock()
	r.Observer.Update(fn)
}

func (r *Runner) complete(ctx context.Context, system, prompt string, maxTokens int) (string, error) {
	resp, err := agent.TimedChat(ctx, r.Provider, llm.Request{
		Model:     r.Model,
		System:    system,
		Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart(prompt)}}},
		MaxTokens: maxTokens,
		Thinking:  r.Thinking,
	}, nil)
	if err != nil {
		return "", err
	}
	r.mu.Lock()
	r.usage = r.usage.Add(resp.Usage)
	r.mu.Unlock()
	if resp.StopReason == llm.StopRefusal {
		return "", agent.ErrRefused
	}
	return resp.Text, nil
}
