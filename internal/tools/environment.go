package tools

import (
	"context"
)

// Env is what tools may touch. Any field may be nil/empty, in which case
// the tools depending on it report they're unavailable.
type Env struct {
	// Workspace is the agent's sandbox directory.
	Workspace string
	// Search configures web search.
	Search SearchConfig
	// Attachments returns the documents attached to the conversation.
	Attachments func() []Attachment
	// Memory is the long-term memory store.
	Memory Memory
	// OnPlan receives plan updates.
	OnPlan func([]PlanItem)
	// Skills serves the enabled skills.
	Skills Skills
	// Shell runs commands on SSH hosts and the device.
	Shell Shell
}

// Shell runs commands for agents.
type Shell interface {
	// SSH runs command on the saved host named host.
	SSH(ctx context.Context, host, command string) (string, error)
	// Local runs command in the device's shell, in the workspace.
	Local(ctx context.Context, command string) (string, error)
}

// Skills gives models the skills the user installed.
type Skills interface {
	// Load returns a skill's instructions and lists its files.
	Load(name string) (string, error)
	// File returns one of a skill's files.
	File(name, path string) (string, error)
}

// Attachment is a readable document attached to the conversation.
type Attachment struct {
	Name string
	Text string
}

// Memory persists facts about the user across conversations.
type Memory interface {
	Remember(fact string) error
	Forget(fact string) bool
	All() []string
}
