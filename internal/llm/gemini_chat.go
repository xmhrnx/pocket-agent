package llm

import (
	"context"
	"encoding/json"
	"net/url"
)

// Chat implements Provider.
func (p *Gemini) Chat(ctx context.Context, req Request, onEvent func(Event)) (*Response, error) {
	if p.APIKey == "" {
		return nil, ErrNoAPIKey
	}
	body := map[string]any{"contents": geminiContents(req.Messages)}
	if req.System != "" {
		body["systemInstruction"] = gmContent{Parts: []gmPart{{Text: req.System}}}
	}
	if len(req.Tools) > 0 {
		var decls []map[string]any
		for _, t := range req.Tools {
			d := map[string]any{"name": t.Name, "description": t.Description}
			if props, ok := t.Schema["properties"].(map[string]any); ok && len(props) > 0 {
				d["parameters"] = geminiSchema(t.Schema)
			}
			decls = append(decls, d)
		}
		body["tools"] = []map[string]any{{"functionDeclarations": decls}}
	}
	gen := map[string]any{}
	if req.Temperature != nil {
		gen["temperature"] = *req.Temperature
	}
	if req.MaxTokens > 0 {
		gen["maxOutputTokens"] = req.MaxTokens
	}
	if tc := geminiThinking(req); len(tc) > 0 {
		gen["thinkingConfig"] = tc
	}
	if len(gen) > 0 {
		body["generationConfig"] = gen
	}
	u := p.base() + "/models/" + url.PathEscape(req.Model) + ":streamGenerateContent?alt=sse"
	resp, err := postJSON(ctx, "Gemini", u, map[string]string{"x-goog-api-key": p.APIKey}, body)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	col := newCollector(onEvent)
	var native []gmPart
	var calls []ToolCall
	err = readSSE(resp.Body, func(_, data string) error {
		var chunk struct {
			Candidates []struct {
				Content      gmContent `json:"content"`
				FinishReason string    `json:"finishReason"`
			} `json:"candidates"`
			UsageMetadata *struct {
				PromptTokenCount     int `json:"promptTokenCount"`
				CandidatesTokenCount int `json:"candidatesTokenCount"`
				ThoughtsTokenCount   int `json:"thoughtsTokenCount"`
			} `json:"usageMetadata"`
			PromptFeedback *struct {
				BlockReason string `json:"blockReason"`
			} `json:"promptFeedback"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return nil //nolint:nilerr // a line that isn't JSON (keep-alive) is skipped, not an error
		}
		if chunk.Error != nil {
			return &APIError{Provider: "Gemini", Message: chunk.Error.Message}
		}
		if chunk.PromptFeedback != nil && chunk.PromptFeedback.BlockReason != "" {
			return &APIError{Provider: "Gemini", Message: "the prompt was blocked (" + chunk.PromptFeedback.BlockReason + ")"}
		}
		if u := chunk.UsageMetadata; u != nil {
			col.resp.Usage = Usage{InputTokens: u.PromptTokenCount, OutputTokens: u.CandidatesTokenCount + u.ThoughtsTokenCount}
		}
		for _, c := range chunk.Candidates {
			for _, part := range c.Content.Parts {
				native = append(native, part)
				switch {
				case part.FunctionCall != nil:
					id := part.FunctionCall.ID
					if id == "" {
						id = newCallID()
					}
					calls = append(calls, ToolCall{ID: id, Name: part.FunctionCall.Name, Args: part.FunctionCall.Args})
				case part.Thought:
					col.reasoningDelta(part.Text)
				default:
					col.textDelta(part.Text)
				}
			}
			if c.FinishReason != "" {
				col.resp.StopReason = normalizeFinish(c.FinishReason)
				if c.FinishReason == "SAFETY" || c.FinishReason == "PROHIBITED_CONTENT" {
					col.resp.StopReason = StopRefusal
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, c := range calls {
		col.toolCall(c)
	}
	if len(calls) > 0 {
		col.resp.StopReason = StopToolCalls
	}
	col.resp.Native = mergeTextParts(native)
	return col.finish(), nil
}

// mergeTextParts joins consecutive plain text parts so replayed history
// stays compact; parts carrying signatures or calls are kept as is.
func mergeTextParts(parts []gmPart) []gmPart {
	var out []gmPart
	for _, p := range parts {
		plain := p.FunctionCall == nil && p.InlineData == nil && p.ThoughtSignature == ""
		if n := len(out); n > 0 && plain {
			last := &out[n-1]
			if last.FunctionCall == nil && last.InlineData == nil && last.ThoughtSignature == "" && last.Thought == p.Thought {
				last.Text += p.Text
				continue
			}
		}
		out = append(out, p)
	}
	return out
}
