package local

import (
	"context"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// Provider exposes the engine as an llm.Provider; model IDs are GGUF
// file names inside the models directory.
type Provider struct {
	Engine Engine
	Store  *Store
	// Options returns the current load options and sampling settings.
	Options func() (LoadOptions, GenParams)
	// OnLoad, when set, is told when a model starts and finishes loading.
	OnLoad func(model string, loading bool)

	mu sync.Mutex
}

// Chat implements llm.Provider. Tools are offered through a prompt
// protocol (<tool_call>{json}</tool_call>, the Hermes/Qwen convention)
// since llama.cpp's built-in templates have no tool support.
func (p *Provider) Chat(ctx context.Context, req llm.Request, onEvent func(llm.Event)) (*llm.Response, error) {
	if !p.Engine.Available() {
		return nil, ErrUnavailable
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	path := filepath.Join(p.Store.Dir(), req.Model)
	opts, gen := LoadOptions{GPULayers: -1}, DefaultGenParams()
	if p.Options != nil {
		opts, gen = p.Options()
	}
	if p.Engine.Loaded() != path {
		if p.OnLoad != nil {
			p.OnLoad(req.Model, true)
		}
		err := p.Engine.Load(path, opts)
		if p.OnLoad != nil {
			p.OnLoad(req.Model, false)
		}
		if err != nil {
			return nil, err
		}
	}
	if req.Temperature != nil {
		gen.Temperature = float32(*req.Temperature)
	}
	if req.MaxTokens > 0 {
		gen.MaxTokens = req.MaxTokens
	}

	msgs := templateMessages(req)
	prompt, err := p.prompt(msgs, req.Thinking)
	if err != nil {
		return nil, err
	}
	// Drop the oldest turns until the prompt leaves room to answer.
	window := p.Engine.ContextSize()
	reserve := gen.MaxTokens
	if reserve <= 0 {
		reserve = window / 4
	}
	budget := window - min(reserve, window/3)
	for len(msgs) > 2 && p.Engine.CountTokens(prompt) > budget {
		msgs = append(msgs[:1], msgs[2:]...)
		if prompt, err = p.prompt(msgs, req.Thinking); err != nil {
			return nil, err
		}
	}

	// No reply limit: the rest of the context window.
	if gen.MaxTokens <= 0 {
		gen.MaxTokens = max(window-p.Engine.CountTokens(prompt), 64)
	}
	col := &collector{onEvent: onEvent, tools: len(req.Tools) > 0}
	if strings.HasSuffix(strings.TrimSpace(prompt), "<think>") {
		// The template opened the thinking block itself (DeepSeek-R1 and
		// others): what the model writes first is its thinking.
		col.think.Feed("<think>")
	}
	maxThought := thinkingBudget(req.Thinking)
	thought := 0
	stats, err := p.Engine.Generate(ctx, prompt, gen, func(piece string) bool {
		col.feed(piece)
		if col.think.InThink() {
			thought++
			if maxThought > 0 && thought >= maxThought {
				return false
			}
		}
		return true
	})
	input, output := stats.PromptTokens, stats.GeneratedTokens
	if err == nil && maxThought > 0 && col.think.InThink() && thought >= maxThought {
		// Out of thinking budget: close the block and let it answer.
		const end = "\n</think>\n\n"
		col.feed(end)
		gen.MaxTokens = max(gen.MaxTokens-output, 64)
		stats, err = p.Engine.Generate(ctx, prompt+col.raw.String(), gen, func(piece string) bool {
			col.feed(piece)
			return true
		})
		output += stats.GeneratedTokens
	}
	if err != nil && ctx.Err() == nil {
		return nil, err
	}
	resp := col.finish()
	resp.Usage = llm.Usage{InputTokens: input, OutputTokens: output}
	// A canceled reply is returned with the context's error.
	return resp, err
}
