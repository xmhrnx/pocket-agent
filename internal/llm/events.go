package llm

// EventKind classifies streaming events.
type EventKind int

const (
	// EventText carries a piece of the reply.
	EventText EventKind = iota
	// EventReasoning carries a piece of the model's visible thinking.
	EventReasoning
	// EventToolCall reports a complete tool call.
	EventToolCall
)

// Event is one streaming update.
type Event struct {
	Kind     EventKind
	Text     string
	ToolCall ToolCall
}
