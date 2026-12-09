package store

import (
	"time"

	"github.com/mehran9675/pocket-agent/internal/tools"
)

// BlockKind classifies parts of an assistant turn.
type BlockKind string

// The block kinds.
const (
	BlockText      BlockKind = "text"
	BlockReasoning BlockKind = "reasoning"
	BlockTool      BlockKind = "tool"
)

// ToolStatus is the state of a tool run.
type ToolStatus string

// The tool run states.
const (
	ToolPending  ToolStatus = "pending" // waiting for approval
	ToolRunning  ToolStatus = "running"
	ToolDone     ToolStatus = "done"
	ToolError    ToolStatus = "error"
	ToolDenied   ToolStatus = "denied"
	ToolCanceled ToolStatus = "canceled"
)

// ToolRun records one tool call.
type ToolRun struct {
	CallID   string         `json:"callId"`
	Name     string         `json:"name"`
	Args     string         `json:"args"`
	Result   string         `json:"result,omitempty"`
	IsError  bool           `json:"isError,omitempty"`
	Status   ToolStatus     `json:"status"`
	Started  time.Time      `json:"started"`
	Duration time.Duration  `json:"duration,omitempty"`
	Sources  []tools.Source `json:"sources,omitempty"`
	Files    []string       `json:"files,omitempty"`
}

// Block is one part of an assistant turn: text, visible thinking, or a
// tool call with its result.
type Block struct {
	Kind BlockKind `json:"kind"`
	Text string    `json:"text,omitempty"`
	Tool *ToolRun  `json:"tool,omitempty"`
}

// Attachment is a file attached to a user message. The bytes live in
// the attachments directory.
type Attachment struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Kind  string `json:"kind"` // image or document
	MIME  string `json:"mime"`
	Size  int64  `json:"size"`
	Pages int    `json:"pages,omitempty"`
	// Chars is the extracted text length of documents.
	Chars int `json:"chars,omitempty"`
}
