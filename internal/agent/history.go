package agent

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

// inlineChars is how much of a document goes straight into the prompt;
// the rest is reachable with read_attachment.
const inlineChars = 40000

// BuildHistory converts a conversation's messages to model messages.
// Images are only sent when vision is set.
func BuildHistory(st *store.Store, msgs []*store.Message, vision bool) []llm.Message {
	var out []llm.Message
	for _, m := range msgs {
		switch m.Role {
		case llm.RoleUser:
			out = append(out, userMessage(st, m, vision))
		case llm.RoleAssistant:
			out = append(out, assistantMessages(m)...)
		case llm.RoleSystem, llm.RoleTool:
			// Stored turns are the user's and the assistant's; tool
			// results are part of the assistant's blocks.
		}
	}
	return out
}
