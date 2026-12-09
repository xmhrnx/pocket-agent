package llm

import (
	"context"
	"encoding/json"
	"sort"
)

// Chat implements Provider.
func (p *OpenAI) Chat(ctx context.Context, req Request, onEvent func(Event)) (*Response, error) {
	if p.APIKey == "" && !p.KeyOptional {
		return nil, ErrNoAPIKey
	}
	body := map[string]any{
		"model":    req.Model,
		"messages": oaMessages(req.System, req.Messages),
		"stream":   true,
	}
	if !p.NoStreamUsage {
		body["stream_options"] = map[string]any{"include_usage": true}
	}
	if len(req.Tools) > 0 {
		body["tools"] = oaTools(req.Tools)
	}
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if req.MaxTokens > 0 {
		if p.Official {
			body["max_completion_tokens"] = req.MaxTokens
		} else {
			body["max_tokens"] = req.MaxTokens
		}
	}
	p.Thinking.apply(body, req.Thinking)
	resp, err := postJSON(ctx, p.Name, p.base()+"/chat/completions", p.headers(), body)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	col := newCollector(onEvent)
	var think ThinkSplitter
	calls := map[int]*ToolCall{}
	args := map[int][]byte{}
	err = readSSE(resp.Body, func(_, data string) error {
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content          string       `json:"content"`
					ReasoningContent string       `json:"reasoning_content"`
					Reasoning        string       `json:"reasoning"`
					ToolCalls        []oaToolCall `json:"tool_calls"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Usage *struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return nil //nolint:nilerr // a line that isn't JSON (keep-alive) is skipped, not an error
		}
		if chunk.Error != nil {
			return &APIError{Provider: p.Name, Message: chunk.Error.Message}
		}
		if chunk.Usage != nil {
			col.resp.Usage = Usage{InputTokens: chunk.Usage.PromptTokens, OutputTokens: chunk.Usage.CompletionTokens}
		}
		for _, ch := range chunk.Choices {
			d := ch.Delta
			col.reasoningDelta(d.ReasoningContent)
			col.reasoningDelta(d.Reasoning)
			if d.Content != "" {
				t, r := think.Feed(d.Content)
				col.reasoningDelta(r)
				col.textDelta(t)
			}
			for i, tc := range d.ToolCalls {
				idx := i
				if tc.Index != nil {
					idx = *tc.Index
				}
				c, ok := calls[idx]
				if !ok {
					c = &ToolCall{}
					calls[idx] = c
				}
				if tc.ID != "" {
					c.ID = tc.ID
				}
				if tc.Function.Name != "" {
					c.Name += tc.Function.Name
				}
				args[idx] = append(args[idx], tc.Function.Arguments...)
			}
			if ch.FinishReason != "" {
				col.resp.StopReason = normalizeFinish(ch.FinishReason)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	t, r := think.Flush()
	col.reasoningDelta(r)
	col.textDelta(t)
	idxs := make([]int, 0, len(calls))
	for i := range calls {
		idxs = append(idxs, i)
	}
	sort.Ints(idxs)
	for _, i := range idxs {
		c := calls[i]
		c.Args = json.RawMessage(args[i])
		if c.ID == "" {
			c.ID = newCallID()
		}
		col.toolCall(*c)
	}
	return col.finish(), nil
}

// normalizeFinish maps the finish reasons of OpenAI-compatible servers
// and Gemini onto the StopReason constants.
func normalizeFinish(r string) StopReason {
	switch r {
	case "stop", "end_turn", "STOP", "stop_sequence":
		return StopEnd
	case "length", "max_tokens", "MAX_TOKENS":
		return StopLength
	case "tool_calls", "tool_use", "function_call":
		return StopToolCalls
	}
	return StopReason(r)
}
