package research

import (
	"context"
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/agent"
	"strings"
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

func (r *Runner) write(ctx context.Context, goal string) error {
	r.mu.Lock()
	var srcs strings.Builder
	urls := make([]string, r.nextSI)
	for u, i := range r.seen {
		if i >= 0 && i < len(urls) {
			urls[i] = u
		}
	}
	r.mu.Unlock()
	for i, u := range urls {
		fmt.Fprintf(&srcs, "[%d] %s\n", i+1, u)
	}
	length := "a thorough report (roughly 1500-2500 words)"
	maxTokens := 9000
	if r.Small {
		length, maxTokens = "a focused report (roughly 400 words)", 1500
	}
	if r.Depth == store.DepthDeep && !r.Small {
		length, maxTokens = "a comprehensive report (roughly 2500-4000 words)", 14000
	}
	prompt := fmt.Sprintf(`Research request: %s
Goal: %s

Sources:
%s
Research notes (numbered by source):
%s
Write %s in Markdown that answers the request:
- Start with a 2-3 sentence executive summary in bold-free plain prose.
- Then use ## headings for the main themes; use a table where comparing things.
- Cite every factual claim inline with the source number as a markdown link, e.g. [[3]](URL-of-source-3).
- Note disagreements between sources and how recent the information is.
- End with "## Key takeaways" (3-5 bullets). Do not add a sources list; the app shows it.
Use only the notes; say so where the evidence is thin.`, r.Question, goal, srcs.String(), r.notesText(0), length)
	resp, err := agent.TimedChat(ctx, r.Provider, llm.Request{
		Model:     r.Model,
		System:    r.Prompts.Get(agent.PromptResearchWrite) + " Today is " + time.Now().Format("2 January 2006") + ".",
		Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart(prompt)}}},
		MaxTokens: maxTokens,
		Thinking:  r.Thinking,
	}, func(ev llm.Event) {
		if ev.Kind == llm.EventText {
			r.Observer.Text(ev.Text)
		}
	})
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.usage = r.usage.Add(resp.Usage)
	r.mu.Unlock()
	if resp.StopReason == llm.StopRefusal {
		return agent.ErrRefused
	}
	return nil
}
