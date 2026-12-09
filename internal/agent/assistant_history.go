package agent

import (
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

// assistantMessages expands a turn's blocks into the assistant/tool
// message sequence the model produced: text and tool calls, then the
// results, then more text...
func assistantMessages(m *store.Message) []llm.Message {
	var out []llm.Message
	var cur llm.Message
	var results []llm.Message
	flush := func() {
		if cur.Text() == "" && len(cur.ToolCalls) == 0 {
			return
		}
		out = append(out, cur)
		out = append(out, results...)
		cur, results = llm.Message{}, nil
	}
	cur.Role = llm.RoleAssistant
	for _, b := range m.Blocks {
		switch b.Kind {
		case store.BlockText:
			if len(cur.ToolCalls) > 0 {
				flush()
				cur.Role = llm.RoleAssistant
			}
			if strings.TrimSpace(b.Text) != "" {
				cur.Parts = append(cur.Parts, llm.TextPart(b.Text))
			}
		case store.BlockReasoning:
			// Thinking isn't sent back to the model.
		case store.BlockTool:
			t := b.Tool
			if t == nil {
				continue
			}
			args := t.Args
			if args == "" {
				args = "{}"
			}
			cur.ToolCalls = append(cur.ToolCalls, llm.ToolCall{ID: t.CallID, Name: t.Name, Args: []byte(args)})
			result := t.Result
			switch t.Status {
			case store.ToolDenied:
				result = "The user declined this tool call."
			case store.ToolCanceled, store.ToolPending, store.ToolRunning:
				result = "The tool call was canceled."
			case store.ToolDone, store.ToolError:
				// The stored result stands.
			}
			results = append(results, llm.Message{
				Role: llm.RoleTool, ToolCallID: t.CallID, ToolName: t.Name,
				Parts: []llm.Part{llm.TextPart(result)}, IsError: t.IsError || t.Status != store.ToolDone,
			})
		}
	}
	cur.Role = llm.RoleAssistant
	flush()
	if len(out) == 0 && m.Error == "" {
		out = append(out, llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart("(no reply)")}})
	}
	// A turn that ends on tool results needs a closing assistant text
	// for providers that require alternation.
	if n := len(out); n > 0 && out[n-1].Role == llm.RoleTool {
		out = append(out, llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart("(stopped)")}})
	}
	return out
}
