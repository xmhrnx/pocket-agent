package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Chat implements Provider.
func (p *Anthropic) Chat(ctx context.Context, req Request, onEvent func(Event)) (*Response, error) {
	if p.APIKey == "" {
		return nil, ErrNoAPIKey
	}
	maxTokens := int64(req.MaxTokens)
	if maxTokens == 0 {
		maxTokens = 32000
	}
	params := anthropic.MessageNewParams{
		Model:     req.Model,
		MaxTokens: maxTokens,
		Messages:  anthropicMessages(req.Messages),
	}
	if req.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: req.System}}
	}
	for _, t := range req.Tools {
		schema := anthropic.ToolInputSchemaParam{}
		if props, ok := t.Schema["properties"]; ok {
			schema.Properties = props
		}
		if reqd, ok := t.Schema["required"].([]string); ok {
			schema.Required = reqd
		}
		tool := anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: schema,
			// Large inputs (a file the agent writes) stream as they're
			// generated; the tool layer validates the JSON before running.
			EagerInputStreaming: anthropic.Bool(true),
		}
		params.Tools = append(params.Tools, anthropic.ToolUnionParam{OfTool: &tool})
	}
	if adaptiveThinking(req.Model) {
		setAnthropicThinking(&params, req)
	}
	var opts []option.RequestOption
	if refusalFallback(req.Model) {
		opts = append(opts,
			option.WithHeaderAdd("anthropic-beta", "server-side-fallback-2026-07-01"),
			option.WithJSONSet("fallbacks", "default"))
	}

	client := p.client()
	stream := client.Messages.NewStreaming(ctx, params, opts...)
	defer func() { _ = stream.Close() }()
	col := newCollector(onEvent)
	msg := anthropic.Message{}
	for stream.Next() {
		ev := stream.Current()
		if err := msg.Accumulate(ev); err != nil {
			return nil, fmt.Errorf("reading the Anthropic stream: %w", err)
		}
		if d, ok := ev.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			switch delta := d.Delta.AsAny().(type) {
			case anthropic.TextDelta:
				col.textDelta(delta.Text)
			case anthropic.ThinkingDelta:
				col.reasoningDelta(delta.Thinking)
			}
		}
	}
	if err := stream.Err(); err != nil {
		return nil, anthropicError(err)
	}
	for _, block := range msg.Content {
		if tu, ok := block.AsAny().(anthropic.ToolUseBlock); ok {
			col.toolCall(ToolCall{ID: tu.ID, Name: tu.Name, Args: json.RawMessage(tu.JSON.Input.Raw())})
		}
	}
	// Cached prompt tokens are still read by the model and count
	// against budgets.
	in := msg.Usage.InputTokens + msg.Usage.CacheReadInputTokens + msg.Usage.CacheCreationInputTokens
	col.resp.Usage = Usage{InputTokens: int(in), OutputTokens: int(msg.Usage.OutputTokens)}
	switch msg.StopReason {
	case anthropic.StopReasonToolUse:
		col.resp.StopReason = StopToolCalls
	case anthropic.StopReasonMaxTokens:
		col.resp.StopReason = StopLength
	case anthropic.StopReasonRefusal:
		col.resp.StopReason = StopRefusal
	default:
		col.resp.StopReason = StopEnd
	}
	col.resp.Native = msg.ToParam()
	return col.finish(), nil
}

// setAnthropicThinking sets adaptive thinking and its effort from req.
func setAnthropicThinking(params *anthropic.MessageNewParams, req Request) {
	if req.Thinking == ThinkingOff {
		params.Thinking = anthropic.ThinkingConfigParamUnion{OfDisabled: &anthropic.ThinkingConfigDisabledParam{}}
		return
	}
	display := anthropic.ThinkingConfigAdaptiveDisplayOmitted
	if req.Reasoning {
		display = anthropic.ThinkingConfigAdaptiveDisplaySummarized
	}
	params.Thinking = anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{Display: display}}
	if req.Thinking != ThinkingAuto {
		params.OutputConfig = anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(req.Thinking)}
	}
}

// anthropicError turns the SDK's API errors into *APIError.
func anthropicError(err error) error {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return err
	}
	msg := extractErrorMessage([]byte(apiErr.RawJSON()))
	if msg == "" {
		msg = apiErr.Error()
	}
	switch apiErr.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		msg = "authentication failed - check the API key (" + msg + ")"
	case http.StatusTooManyRequests:
		msg = "rate limited - " + msg
	case 529:
		msg = "the API is overloaded - try again shortly"
	}
	return &APIError{Provider: "Anthropic", Status: apiErr.StatusCode, Message: msg}
}
