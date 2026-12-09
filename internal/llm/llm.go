// Package llm is Pocket Agent's model-provider layer: one message
// format, one streaming interface, and adapters for the APIs people
// actually use - OpenAI-compatible endpoints (OpenAI, OpenRouter, Groq,
// Mistral, DeepSeek, xAI, Together, Ollama, LM Studio, llama.cpp
// server, ...), Anthropic and Google Gemini - plus the on-device engine
// in package local, which implements the same Provider interface.
package llm

import (
	"encoding/json"
	"strings"
)

// Role is the author of a message.
type Role string

// The roles a message can have.
const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// PartKind distinguishes message content parts.
type PartKind string

// The kinds of message content.
const (
	PartText  PartKind = "text"
	PartImage PartKind = "image"
)

// Part is one piece of message content.
type Part struct {
	Kind PartKind
	Text string
	// MIME and Data hold an image's encoded bytes (PNG, JPEG, WebP).
	MIME string
	Data []byte
}

// TextPart returns a text part.
func TextPart(s string) Part { return Part{Kind: PartText, Text: s} }

// ToolCall is a model's request to run a tool.
type ToolCall struct {
	ID   string
	Name string
	// Args is the JSON arguments object.
	Args json.RawMessage
}

// Message is one turn of a conversation in provider-neutral form.
type Message struct {
	Role  Role
	Parts []Part
	// ToolCalls are requested by an assistant message.
	ToolCalls []ToolCall
	// ToolCallID and ToolName identify the call a tool message answers.
	ToolCallID string
	ToolName   string
	// IsError marks a failed tool result.
	IsError bool
	// Native holds the provider's own encoding of an assistant message
	// (thinking blocks with signatures, say) for replay within the same
	// tool loop. It isn't persisted; Parts and ToolCalls stay canonical.
	Native any
}

// Text concatenates the message's text parts.
func (m Message) Text() string {
	var b strings.Builder
	for _, p := range m.Parts {
		if p.Kind == PartText {
			b.WriteString(p.Text)
		}
	}
	return b.String()
}
