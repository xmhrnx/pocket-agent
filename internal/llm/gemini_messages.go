package llm

import (
	"encoding/base64"
	"encoding/json"
)

type gmPart struct {
	Text       string `json:"text,omitempty"`
	Thought    bool   `json:"thought,omitempty"`
	InlineData *struct {
		MimeType string `json:"mimeType"`
		Data     string `json:"data"`
	} `json:"inlineData,omitempty"`
	FunctionCall *struct {
		Name string          `json:"name"`
		Args json.RawMessage `json:"args,omitempty"`
		ID   string          `json:"id,omitempty"`
	} `json:"functionCall,omitempty"`
	FunctionResponse *struct {
		Name     string         `json:"name"`
		Response map[string]any `json:"response"`
		ID       string         `json:"id,omitempty"`
	} `json:"functionResponse,omitempty"`
	ThoughtSignature string `json:"thoughtSignature,omitempty"`
}

type gmContent struct {
	Role  string   `json:"role,omitempty"`
	Parts []gmPart `json:"parts"`
}

func geminiContents(msgs []Message) []gmContent {
	var out []gmContent
	add := func(role string, parts ...gmPart) {
		if n := len(out); n > 0 && out[n-1].Role == role {
			out[n-1].Parts = append(out[n-1].Parts, parts...)
			return
		}
		out = append(out, gmContent{Role: role, Parts: parts})
	}
	for _, m := range msgs {
		switch m.Role {
		case RoleTool:
			var p gmPart
			p.FunctionResponse = &struct {
				Name     string         `json:"name"`
				Response map[string]any `json:"response"`
				ID       string         `json:"id,omitempty"`
			}{Name: m.ToolName, Response: map[string]any{"content": m.Text(), "is_error": m.IsError}}
			add("user", p)
		case RoleAssistant:
			if native, ok := m.Native.([]gmPart); ok {
				add("model", native...)
				continue
			}
			var parts []gmPart
			if t := m.Text(); t != "" {
				parts = append(parts, gmPart{Text: t})
			}
			for _, tc := range m.ToolCalls {
				var p gmPart
				p.FunctionCall = &struct {
					Name string          `json:"name"`
					Args json.RawMessage `json:"args,omitempty"`
					ID   string          `json:"id,omitempty"`
				}{Name: tc.Name, Args: tc.Args}
				parts = append(parts, p)
			}
			if len(parts) == 0 {
				parts = append(parts, gmPart{Text: " "})
			}
			add("model", parts...)
		default:
			var parts []gmPart
			for _, part := range m.Parts {
				switch part.Kind {
				case PartImage:
					var p gmPart
					p.InlineData = &struct {
						MimeType string `json:"mimeType"`
						Data     string `json:"data"`
					}{part.MIME, base64.StdEncoding.EncodeToString(part.Data)}
					parts = append(parts, p)
				case PartText:
					if part.Text != "" {
						parts = append(parts, gmPart{Text: part.Text})
					}
				}
			}
			if len(parts) == 0 {
				parts = append(parts, gmPart{Text: "."})
			}
			add("user", parts...)
		}
	}
	return out
}

// geminiSchema strips JSON Schema keywords the API rejects.
func geminiSchema(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range t {
			switch k {
			case "additionalProperties", "$schema", "default", "examples":
				continue
			}
			out[k] = geminiSchema(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = geminiSchema(t[i])
		}
		return out
	}
	return v
}
