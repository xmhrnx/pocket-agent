package store

import (
	"strings"
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// Message is one turn of a conversation.
type Message struct {
	ID      string    `json:"id"`
	Role    llm.Role  `json:"role"`
	Created time.Time `json:"created"`
	// Text is a user message's text.
	Text        string       `json:"text,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	// Blocks make up an assistant turn.
	Blocks  []Block   `json:"blocks,omitempty"`
	Model   string    `json:"model,omitempty"`
	Usage   llm.Usage `json:"usage,omitzero"`
	Error   string    `json:"error,omitempty"`
	Stopped bool      `json:"stopped,omitempty"`
	// Paused is set when an agent stopped at a limit (steps or tokens)
	// and can pick up where it left off.
	Paused bool `json:"paused,omitempty"`
	// WrapUp marks a user message asking a paused agent for its results
	// now; the turn it starts may not call tools.
	WrapUp bool `json:"wrapUp,omitempty"`
	// Compacted is set on a reply whose turn summarized earlier messages.
	Compacted bool             `json:"compacted,omitempty"`
	Plan      []tools.PlanItem `json:"plan,omitempty"`
	Research  *Research        `json:"research,omitempty"`
	Duration  time.Duration    `json:"duration,omitempty"`
	// Streaming is set while a reply is being generated.
	Streaming bool `json:"-"`
	Version   int  `json:"-"`
}

// ReplyText concatenates an assistant turn's text blocks.
func (m *Message) ReplyText() string {
	var b strings.Builder
	for _, bl := range m.Blocks {
		if bl.Kind == BlockText {
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
				b.WriteString("\n\n")
			}
			b.WriteString(bl.Text)
		}
	}
	return b.String()
}

// Sources collects every source cited by tool runs in the turn.
func (m *Message) Sources() []tools.Source {
	seen := map[string]bool{}
	var out []tools.Source
	add := func(s tools.Source) {
		if s.URL == "" || seen[s.URL] {
			return
		}
		seen[s.URL] = true
		out = append(out, s)
	}
	if m.Research != nil {
		for _, s := range m.Research.Sources {
			add(s)
		}
	}
	for _, bl := range m.Blocks {
		if bl.Tool != nil && bl.Tool.Name == tools.ToolFetchURL {
			for _, s := range bl.Tool.Sources {
				add(s)
			}
		}
	}
	return out
}

// Files lists workspace files changed in the turn.
func (m *Message) Files() []string {
	seen := map[string]bool{}
	var out []string
	for _, bl := range m.Blocks {
		if bl.Tool == nil {
			continue
		}
		for _, f := range bl.Tool.Files {
			if !seen[f] {
				seen[f] = true
				out = append(out, f)
			}
		}
	}
	return out
}
