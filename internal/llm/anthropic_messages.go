package llm

import (
	"encoding/base64"
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go"
)

func anthropicMessages(msgs []Message) []anthropic.MessageParam {
	var out []anthropic.MessageParam
	var pendingResults []anthropic.ContentBlockParamUnion
	flush := func() {
		if len(pendingResults) > 0 {
			// All results of one assistant turn go back in a single user
			// message.
			out = append(out, anthropic.NewUserMessage(pendingResults...))
			pendingResults = nil
		}
	}
	for _, m := range msgs {
		switch m.Role {
		case RoleTool:
			pendingResults = append(pendingResults, anthropic.NewToolResultBlock(m.ToolCallID, m.Text(), m.IsError))
		case RoleAssistant:
			flush()
			if native, ok := m.Native.(anthropic.MessageParam); ok {
				out = append(out, native)
				continue
			}
			var blocks []anthropic.ContentBlockParamUnion
			if t := m.Text(); t != "" {
				blocks = append(blocks, anthropic.NewTextBlock(t))
			}
			for _, tc := range m.ToolCalls {
				var input any = map[string]any{}
				_ = json.Unmarshal(tc.Args, &input)
				blocks = append(blocks, anthropic.NewToolUseBlock(tc.ID, input, tc.Name))
			}
			if len(blocks) == 0 {
				blocks = append(blocks, anthropic.NewTextBlock("(no reply)"))
			}
			out = append(out, anthropic.NewAssistantMessage(blocks...))
		default:
			flush()
			var blocks []anthropic.ContentBlockParamUnion
			for _, part := range m.Parts {
				switch part.Kind {
				case PartImage:
					blocks = append(blocks, anthropic.NewImageBlockBase64(part.MIME, base64.StdEncoding.EncodeToString(part.Data)))
				case PartText:
					if part.Text != "" {
						blocks = append(blocks, anthropic.NewTextBlock(part.Text))
					}
				}
			}
			if len(blocks) == 0 {
				blocks = append(blocks, anthropic.NewTextBlock("."))
			}
			out = append(out, anthropic.NewUserMessage(blocks...))
		}
	}
	flush()
	return out
}
