package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var toolNameRE = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// Tools connects if needed and lists the server's tools, adapted to
// Pocket Agent tools named mcp_<server>_<tool>.
func (c *MCPClient) Tools(ctx context.Context) ([]*Tool, error) {
	if err := c.connect(ctx); err != nil {
		return nil, err
	}
	var tools []*Tool
	cursor := ""
	for range 10 {
		var params any
		if cursor != "" {
			params = map[string]any{"cursor": cursor}
		}
		raw, err := c.call(ctx, "tools/list", params)
		if err != nil {
			return nil, err
		}
		var res struct {
			Tools []struct {
				Name        string         `json:"name"`
				Title       string         `json:"title"`
				Description string         `json:"description"`
				InputSchema map[string]any `json:"inputSchema"`
				Annotations struct {
					ReadOnlyHint    bool `json:"readOnlyHint"`
					DestructiveHint bool `json:"destructiveHint"`
				} `json:"annotations"`
			} `json:"tools"`
			NextCursor string `json:"nextCursor"`
		}
		if err := json.Unmarshal(raw, &res); err != nil {
			return nil, err
		}
		prefix := "mcp_" + strings.ToLower(toolNameRE.ReplaceAllString(c.cfg.Name, "_")) + "_"
		for _, t := range res.Tools {
			remote := t.Name
			title := t.Title
			if title == "" {
				title = t.Name
			}
			name := prefix + toolNameRE.ReplaceAllString(t.Name, "_")
			if len(name) > 64 {
				name = name[:64]
			}
			schema := t.InputSchema
			if schema == nil {
				schema = object(map[string]any{})
			}
			tools = append(tools, &Tool{
				Name:        name,
				Title:       title,
				Description: fmt.Sprintf("[%s] %s", c.cfg.Name, t.Description),
				Icon:        "plug",
				Group:       "MCP · " + c.cfg.Name,
				Schema:      schema,
				Approval:    !t.Annotations.ReadOnlyHint,
				Run: func(ctx context.Context, _ *Env, args json.RawMessage) Result {
					return c.CallTool(ctx, remote, args)
				},
			})
		}
		if res.NextCursor == "" {
			break
		}
		cursor = res.NextCursor
	}
	return tools, nil
}
