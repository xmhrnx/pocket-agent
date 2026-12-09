package local

import (
	"context"
	"strings"
	"testing"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// scriptEngine replies with pieces, one per token, and records prompts.
type scriptEngine struct {
	loaded  string
	pieces  []string
	prompts []string
}

func (e *scriptEngine) Available() bool                       { return true }
func (e *scriptEngine) Problem() string                       { return "" }
func (e *scriptEngine) Load(path string, _ LoadOptions) error { e.loaded = path; return nil }
func (e *scriptEngine) Loaded() string                        { return e.loaded }
func (e *scriptEngine) Unload()                               { e.loaded = "" }
func (e *scriptEngine) ContextSize() int                      { return 4096 }
func (e *scriptEngine) CountTokens(s string) int              { return len(s) / 4 }
func (e *scriptEngine) ApplyTemplate(msgs []TemplateMessage, _ bool) (string, error) {
	var b strings.Builder
	for _, m := range msgs {
		b.WriteString(m.Role + ": " + m.Content + "\n")
	}
	b.WriteString("assistant: ")
	return b.String(), nil
}

func (e *scriptEngine) Generate(_ context.Context, prompt string, p GenParams, onPiece func(string) bool) (Stats, error) {
	e.prompts = append(e.prompts, prompt)
	st := Stats{PromptTokens: len(prompt) / 4}
	pieces := e.pieces
	if len(e.prompts) > 1 {
		pieces = []string{"The", " answer", "."}
	}
	for _, piece := range pieces {
		if st.GeneratedTokens >= p.MaxTokens {
			break
		}
		st.GeneratedTokens++
		if !onPiece(piece) {
			break
		}
	}
	return st, nil
}

func thinkingReply(t *testing.T, level llm.Thinking, n int) (*scriptEngine, *llm.Response) {
	t.Helper()
	e := &scriptEngine{pieces: []string{"<think>"}}
	for range n {
		e.pieces = append(e.pieces, " hmm")
	}
	e.pieces = append(e.pieces, "</think>", "Done", ".")
	p := &Provider{Engine: e, Store: NewStore(t.TempDir())}
	resp, err := p.Chat(context.Background(), llm.Request{
		Model: "m.gguf", Thinking: level,
		Messages: []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{{Kind: llm.PartText, Text: "hi"}}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e, resp
}

func TestThinkingBudgetCutsThinkingShort(t *testing.T) {
	e, resp := thinkingReply(t, llm.ThinkingLow, 1000)
	if len(e.prompts) != 2 {
		t.Fatalf("generated %d times, want 2 (think, then answer)", len(e.prompts))
	}
	if !strings.HasSuffix(e.prompts[1], "</think>\n\n") || !strings.HasPrefix(e.prompts[1], e.prompts[0]+"<think>") {
		t.Errorf("answer prompt doesn't continue the thinking and close it: %q", e.prompts[1][len(e.prompts[0]):][:40])
	}
	if got := strings.Count(resp.Reasoning, "hmm"); got >= 256 {
		t.Errorf("thought for %d tokens, budget is 256", got)
	}
	if resp.Text != "The answer." {
		t.Errorf("reply %q", resp.Text)
	}
}

func TestThinkingWithinBudgetRunsOnce(t *testing.T) {
	for _, level := range []llm.Thinking{llm.ThinkingAuto, llm.ThinkingHigh, llm.ThinkingMedium} {
		e, resp := thinkingReply(t, level, 50)
		if len(e.prompts) != 1 || resp.Text != "Done." || strings.Count(resp.Reasoning, "hmm") != 50 {
			t.Errorf("%q: %d generations, reply %q", level, len(e.prompts), resp.Text)
		}
	}
}
