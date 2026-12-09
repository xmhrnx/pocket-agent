package llm

import (
	"encoding/base64"
)

type oaMessage struct {
	Role       string       `json:"role"`
	Content    any          `json:"content"`
	ToolCalls  []oaToolCall `json:"tool_calls,omitempty"`
	ToolCallID string       `json:"tool_call_id,omitempty"`
	Name       string       `json:"name,omitempty"`
}

type oaToolCall struct {
	Index    *int   `json:"index,omitempty"`
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type oaContentPart struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL *struct {
		URL string `json:"url"`
	} `json:"image_url,omitempty"`
}

func oaMessages(system string, msgs []Message) []oaMessage {
	var out []oaMessage
	if system != "" {
		out = append(out, oaMessage{Role: "system", Content: system})
	}
	for _, m := range msgs {
		switch m.Role {
		case RoleTool:
			out = append(out, oaMessage{Role: "tool", Content: m.Text(), ToolCallID: m.ToolCallID})
		case RoleAssistant:
			om := oaMessage{Role: "assistant", Content: m.Text()}
			for _, tc := range m.ToolCalls {
				var c oaToolCall
				c.ID, c.Type = tc.ID, "function"
				c.Function.Name, c.Function.Arguments = tc.Name, string(tc.Args)
				om.ToolCalls = append(om.ToolCalls, c)
			}
			if len(om.ToolCalls) > 0 && m.Text() == "" {
				om.Content = nil
			}
			out = append(out, om)
		default:
			role := string(m.Role)
			hasImage := false
			for _, part := range m.Parts {
				if part.Kind == PartImage {
					hasImage = true
				}
			}
			if !hasImage {
				out = append(out, oaMessage{Role: role, Content: m.Text()})
				continue
			}
			var parts []oaContentPart
			for _, part := range m.Parts {
				switch part.Kind {
				case PartText:
					parts = append(parts, oaContentPart{Type: "text", Text: part.Text})
				case PartImage:
					cp := oaContentPart{Type: "image_url"}
					cp.ImageURL = &struct {
						URL string `json:"url"`
					}{URL: "data:" + part.MIME + ";base64," + base64.StdEncoding.EncodeToString(part.Data)}
					parts = append(parts, cp)
				}
			}
			out = append(out, oaMessage{Role: role, Content: parts})
		}
	}
	return out
}

func oaTools(tools []ToolSpec) []map[string]any {
	var out []map[string]any
	for _, t := range tools {
		schema := t.Schema
		if schema == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		out = append(out, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"parameters":  schema,
			},
		})
	}
	return out
}
