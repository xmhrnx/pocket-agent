package local

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

var toolCallRE = regexp.MustCompile(`(?s)<tool_call>\s*(\{.*?\})\s*</tool_call>`)

// collector splits thinking and tool calls out of the raw text stream.
type collector struct {
	onEvent func(llm.Event)
	tools   bool
	think   llm.ThinkSplitter
	// raw is everything the model wrote, tags included.
	raw    strings.Builder
	text   strings.Builder
	reason strings.Builder
	// held is reply text not yet shown because it may start a tool call.
	held string
}

func (c *collector) emit(kind llm.EventKind, s string) {
	if s != "" && c.onEvent != nil {
		c.onEvent(llm.Event{Kind: kind, Text: s})
	}
}

func (c *collector) feed(piece string) {
	c.raw.WriteString(piece)
	t, r := c.think.Feed(piece)
	c.reason.WriteString(r)
	c.emit(llm.EventReasoning, r)
	c.reply(t)
}

func (c *collector) reply(t string) {
	c.text.WriteString(t)
	if !c.tools {
		c.emit(llm.EventText, t)
		return
	}
	// Show text up to a possible "<tool_call>" start; hold the rest.
	s := c.held + t
	if i := strings.Index(s, "<tool_call>"); i >= 0 {
		c.emit(llm.EventText, s[:i])
		c.held = s[i:]
		return
	}
	keep := 0
	for n := min(len("<tool_call>")-1, len(s)); n > 0; n-- {
		if strings.HasSuffix(s, "<tool_call>"[:n]) {
			keep = n
			break
		}
	}
	c.emit(llm.EventText, s[:len(s)-keep])
	c.held = s[len(s)-keep:]
}

func (c *collector) finish() *llm.Response {
	t, r := c.think.Flush()
	c.reason.WriteString(r)
	c.emit(llm.EventReasoning, r)
	c.reply(t)
	full := c.text.String()
	resp := &llm.Response{Reasoning: c.reason.String(), StopReason: llm.StopEnd}
	if c.tools {
		resp.ToolCalls = c.toolCalls(full)
		if len(resp.ToolCalls) > 0 {
			resp.StopReason = llm.StopToolCalls
		} else if c.held != "" {
			// An unfinished tag: show it as text after all.
			c.emit(llm.EventText, c.held)
		}
		full = strings.TrimSpace(toolCallRE.ReplaceAllString(full, ""))
		if i := strings.Index(full, "<tool_call>"); i >= 0 && len(resp.ToolCalls) > 0 {
			full = strings.TrimSpace(full[:i])
		}
	}
	resp.Text = full
	return resp
}

// toolCalls parses the well-formed tool calls in full and reports each.
func (c *collector) toolCalls(full string) []llm.ToolCall {
	var calls []llm.ToolCall
	for i, m := range toolCallRE.FindAllStringSubmatch(full, -1) {
		var call struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if json.Unmarshal([]byte(m[1]), &call) != nil || call.Name == "" {
			continue
		}
		tc := llm.ToolCall{ID: fmt.Sprintf("local_%d", i), Name: call.Name, Args: call.Arguments}
		if len(tc.Args) == 0 {
			tc.Args = json.RawMessage("{}")
		}
		calls = append(calls, tc)
		if c.onEvent != nil {
			c.onEvent(llm.Event{Kind: llm.EventToolCall, ToolCall: tc})
		}
	}
	return calls
}
