package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// CallTool runs a tool on the server.
func (c *MCPClient) CallTool(ctx context.Context, name string, args json.RawMessage) Result {
	if err := c.connect(ctx); err != nil {
		return Errorf("%v", err)
	}
	raw, err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		// Sessions expire; reconnect once.
		c.mu.Lock()
		c.ready, c.session = false, ""
		c.mu.Unlock()
		if err2 := c.connect(ctx); err2 != nil {
			return Errorf("%v", err)
		}
		if raw, err = c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args}); err != nil {
			return Errorf("%v", err)
		}
	}
	var res struct {
		Content []struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			MimeType string `json:"mimeType"`
			Resource struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"resource"`
		} `json:"content"`
		StructuredContent json.RawMessage `json:"structuredContent"`
		IsError           bool            `json:"isError"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return Errorf("bad response from %s: %v", c.cfg.Name, err)
	}
	var b strings.Builder
	for _, part := range res.Content {
		switch part.Type {
		case "text":
			b.WriteString(part.Text)
		case "resource":
			b.WriteString(part.Resource.Text)
		case "image", "audio":
			fmt.Fprintf(&b, "[%s content: %s]", part.Type, part.MimeType)
		}
		b.WriteByte('\n')
	}
	if b.Len() == 0 && len(res.StructuredContent) > 0 {
		b.Write(res.StructuredContent)
	}
	return Result{Text: truncate(strings.TrimSpace(b.String()), 30000), IsError: res.IsError}
}
