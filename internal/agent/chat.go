package agent

import (
	"context"
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// TimedChat runs a model call, timing its output for Usage.GenMillis.
func TimedChat(ctx context.Context, p llm.Provider, req llm.Request, onEvent func(llm.Event)) (*llm.Response, error) {
	var first time.Time
	resp, err := p.Chat(ctx, req, func(ev llm.Event) {
		if first.IsZero() {
			first = time.Now()
		}
		if onEvent != nil {
			onEvent(ev)
		}
	})
	if resp != nil && !first.IsZero() {
		resp.Usage.GenMillis = time.Since(first).Milliseconds()
	}
	return resp, err
}
