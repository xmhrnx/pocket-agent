package agent

import (
	"fmt"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// trimmedResult is how much of an older tool result is kept.
const trimmedResult = 1000

// CompactToolResults returns msgs with all but the last keep tool
// results cut to an excerpt. Every step resends the whole conversation,
// so without this a long run's input grows with each page it reads and
// its total use grows quadratically. The model can run a tool again for
// anything it needs in full.
func CompactToolResults(msgs []llm.Message, keep int) []llm.Message {
	seen := 0
	var out []llm.Message
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role != llm.RoleTool {
			continue
		}
		seen++
		if seen <= keep {
			continue
		}
		text := msgs[i].Text()
		if len([]rune(text)) <= trimmedResult {
			continue
		}
		if out == nil {
			out = append([]llm.Message(nil), msgs...)
		}
		m := out[i]
		m.Parts = []llm.Part{llm.TextPart(string([]rune(text)[:trimmedResult]) + fmt.Sprintf("\n\n[%d more characters trimmed from this earlier result to save context; run the tool again if you need them]", len([]rune(text))-trimmedResult))}
		out[i] = m
	}
	if out == nil {
		return msgs
	}
	return out
}
