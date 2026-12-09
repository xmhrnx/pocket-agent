package research

import (
	"github.com/mehran9675/pocket-agent/internal/agent"
	"sync"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// Observer receives a research run's progress, on the run's
// goroutines (calls are serialized).
type Observer interface {
	// Update mutates the run's state; the UI applies it on its own
	// goroutine.
	Update(fn func(r *store.Research))
	// Text streams the report.
	Text(delta string)
	Usage(u llm.Usage)
}

// Runner configures a deep research run.
type Runner struct {
	Provider llm.Provider
	Model    string
	Question string
	// Context is earlier conversation the question builds on.
	Context string
	Depth   store.ResearchDepth
	Search  tools.SearchConfig
	Small   bool // small context window: read less, write tighter
	// Thinking sets how much a reasoning model thinks on each call.
	Thinking llm.Thinking
	Observer Observer
	// Prompts are the user's rewritten system prompts.
	Prompts agent.Prompts

	mu     sync.Mutex
	notes  []note
	seen   map[string]int // URL → source index
	usage  llm.Usage
	obsMu  sync.Mutex
	nextSI int
}

type note struct {
	source   int
	question string
	text     string
}

type plan struct {
	Goal    string `json:"goal"`
	Queries []struct {
		Question string `json:"question"`
		Query    string `json:"query"`
	} `json:"queries"`
	Done bool `json:"done"`
}
