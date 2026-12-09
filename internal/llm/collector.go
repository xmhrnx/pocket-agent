package llm

import (
	"encoding/json"
	"strings"
)

// collector assembles a Response from events while forwarding them.
type collector struct {
	resp    Response
	onEvent func(Event)
	text    strings.Builder
	reason  strings.Builder
}

func newCollector(onEvent func(Event)) *collector {
	if onEvent == nil {
		onEvent = func(Event) {}
	}
	return &collector{onEvent: onEvent}
}

func (c *collector) textDelta(s string) {
	if s == "" {
		return
	}
	c.text.WriteString(s)
	c.onEvent(Event{Kind: EventText, Text: s})
}

func (c *collector) reasoningDelta(s string) {
	if s == "" {
		return
	}
	c.reason.WriteString(s)
	c.onEvent(Event{Kind: EventReasoning, Text: s})
}

func (c *collector) toolCall(tc ToolCall) {
	if len(tc.Args) == 0 || !json.Valid(tc.Args) {
		tc.Args = json.RawMessage("{}")
	}
	c.resp.ToolCalls = append(c.resp.ToolCalls, tc)
	c.onEvent(Event{Kind: EventToolCall, ToolCall: tc})
}

func (c *collector) finish() *Response {
	c.resp.Text = c.text.String()
	c.resp.Reasoning = c.reason.String()
	if c.resp.StopReason == "" {
		if len(c.resp.ToolCalls) > 0 {
			c.resp.StopReason = StopToolCalls
		} else {
			c.resp.StopReason = StopEnd
		}
	}
	return &c.resp
}
