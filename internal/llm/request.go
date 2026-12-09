package llm

// ToolSpec describes a tool the model may call.
type ToolSpec struct {
	Name        string
	Description string
	// Schema is the JSON Schema of the arguments object.
	Schema map[string]any
}

// Request is one model call.
type Request struct {
	Model    string
	System   string
	Messages []Message
	Tools    []ToolSpec
	// Temperature is nil for the provider default.
	Temperature *float64
	// MaxTokens caps the reply; 0 uses a sensible default.
	MaxTokens int
	// Reasoning asks reasoning models to show their thinking, where
	// the API exposes a switch for it.
	Reasoning bool
	// Thinking sets how much reasoning models think.
	Thinking Thinking
}
