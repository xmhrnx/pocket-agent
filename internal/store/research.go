package store

import (
	"time"

	"github.com/mehran9675/pocket-agent/internal/tools"
)

// ResearchPhase is the stage of a deep research run.
type ResearchPhase string

// The research phases.
const (
	PhasePlanning     ResearchPhase = "planning"
	PhaseSearching    ResearchPhase = "searching"
	PhaseReading      ResearchPhase = "reading"
	PhaseReflecting   ResearchPhase = "reflecting"
	PhaseWriting      ResearchPhase = "writing"
	PhaseDone         ResearchPhase = "done"
	PhaseFailed       ResearchPhase = "failed"
	PhaseCanceledPart ResearchPhase = "canceled"
)

// ResearchQuery is one line of inquiry.
type ResearchQuery struct {
	Question string `json:"question"`
	Query    string `json:"query"`
	Status   string `json:"status"` // pending, searching, reading, done, failed
	Found    int    `json:"found"`
	Read     int    `json:"read"`
	Round    int    `json:"round"`
}

// Research records a deep research run.
type Research struct {
	Phase   ResearchPhase   `json:"phase"`
	Goal    string          `json:"goal,omitempty"`
	Queries []ResearchQuery `json:"queries"`
	Sources []tools.Source  `json:"sources"`
	Notes   int             `json:"notes"`
	Round   int             `json:"round"`
	Rounds  int             `json:"rounds"`
	Started time.Time       `json:"started"`
	Elapsed time.Duration   `json:"elapsed,omitempty"`
}
