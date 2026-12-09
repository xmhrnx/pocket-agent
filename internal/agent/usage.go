package agent

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
)

// spent is the tokens a step used: what the provider reported, or an
// estimate of four characters a token when it reported nothing, so a
// budget still holds with servers that leave usage out.
func spent(req llm.Request, resp *llm.Response) int {
	if n := resp.Usage.InputTokens + resp.Usage.OutputTokens; n > 0 {
		return n
	}
	chars := len(req.System) + len(resp.Text)
	for _, m := range req.Messages {
		chars += len(m.Text())
		for _, c := range m.ToolCalls {
			chars += len(c.Args)
		}
	}
	for _, c := range resp.ToolCalls {
		chars += len(c.Args)
	}
	for _, t := range req.Tools {
		chars += 200 + len(t.Description)
	}
	return chars / 4
}
