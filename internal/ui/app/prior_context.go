package app

import (
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

// priorContext is the conversation before a research question, for the
// researcher: the user's messages and the replies, long ones cut short.
func priorContext(msgs []*store.Message) string {
	var b strings.Builder
	for _, m := range msgs {
		if m.Role == llm.RoleUser {
			b.WriteString("User: " + m.Text + "\n")
		} else if t := m.ReplyText(); t != "" {
			if r := []rune(t); len(r) > 1500 {
				t = string(r[:1500]) + "…"
			}
			b.WriteString("Assistant: " + t + "\n")
		}
	}
	return b.String()
}
