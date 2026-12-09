package store

import (
	"slices"
	"strings"
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// Mode is how a conversation runs.
type Mode string

// The conversation modes.
const (
	ModeChat     Mode = "chat"
	ModeAgent    Mode = "agent"
	ModeResearch Mode = "research"
)

// ResearchDepth selects how much a deep research run does.
type ResearchDepth string

// The research depths.
const (
	DepthQuick    ResearchDepth = "quick"
	DepthStandard ResearchDepth = "standard"
	DepthDeep     ResearchDepth = "deep"
)

// Conversation is a chat thread.
type Conversation struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
	Model   ModelRef  `json:"model"`
	Mode    Mode      `json:"mode"`
	AgentID string    `json:"agentId,omitempty"`
	Pinned  bool      `json:"pinned,omitempty"`
	// Folder is the ID of the folder the conversation is in, "" for
	// none. Folders hold conversations only, one level deep.
	Folder string `json:"folder,omitempty"`
	// Summary condenses the messages up to and including the one with
	// ID SummaryThrough; later turns send it in their place.
	Summary        string `json:"summary,omitempty"`
	SummaryThrough string `json:"summaryThrough,omitempty"`
	// System overrides the default instructions for this thread.
	System string `json:"system,omitempty"`
	// WebSearch offers web tools in chat mode.
	WebSearch bool          `json:"webSearch,omitempty"`
	Depth     ResearchDepth `json:"depth,omitempty"`
	// Thinking sets how much reasoning models think in this chat.
	Thinking llm.Thinking `json:"thinking,omitempty"`
	Messages []*Message   `json:"messages"`
	// Version increments on every change, for render caches.
	Version int `json:"-"`
}

// Touch marks the conversation changed.
func (c *Conversation) Touch() {
	c.Updated = time.Now()
	c.Version++
}

// Preview is a one-line summary for lists.
func (c *Conversation) Preview() string {
	for _, m := range slices.Backward(c.Messages) {
		t := m.Text
		if m.Role == llm.RoleAssistant {
			t = m.ReplyText()
		}
		if t = strings.TrimSpace(t); t != "" {
			t = strings.Join(strings.Fields(t), " ")
			if r := []rune(t); len(r) > 90 {
				t = string(r[:90]) + "…"
			}
			return t
		}
	}
	return ""
}
