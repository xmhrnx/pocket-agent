package local

import (
	"fmt"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

func templateMessages(req llm.Request) []TemplateMessage {
	system := req.System
	if len(req.Tools) > 0 {
		system += toolPrompt(req.Tools)
	}
	var msgs []TemplateMessage
	if system != "" {
		msgs = append(msgs, TemplateMessage{Role: "system", Content: system})
	}
	for _, m := range req.Messages {
		switch m.Role {
		case llm.RoleTool:
			// Small templates know no tool role; results go back as user
			// turns, tagged.
			content := fmt.Sprintf("<tool_response name=%q>\n%s\n</tool_response>", m.ToolName, m.Text())
			if n := len(msgs); n > 0 && msgs[n-1].Role == "user" && strings.HasPrefix(msgs[n-1].Content, "<tool_response") {
				msgs[n-1].Content += "\n" + content
				continue
			}
			msgs = append(msgs, TemplateMessage{Role: "user", Content: content})
		case llm.RoleAssistant:
			var content strings.Builder
			content.WriteString(m.Text())
			for _, tc := range m.ToolCalls {
				fmt.Fprintf(&content, "\n<tool_call>\n{\"name\": %q, \"arguments\": %s}\n</tool_call>", tc.Name, tc.Args)
			}
			msgs = append(msgs, TemplateMessage{Role: "assistant", Content: strings.TrimSpace(content.String())})
		default:
			var text strings.Builder
			text.WriteString(m.Text())
			for _, part := range m.Parts {
				if part.Kind == llm.PartImage {
					text.WriteString("\n[An image was attached, but this on-device model can't see images.]")
				}
			}
			msgs = append(msgs, TemplateMessage{Role: string(m.Role), Content: text.String()})
		}
	}
	return msgs
}
