package llm

// StopReason is why a model stopped, normalized across providers.
type StopReason string

// The normalized stop reasons; a provider's unrecognized finish reason
// is passed through as is.
const (
	// StopEnd is a natural end of the reply.
	StopEnd StopReason = "stop"
	// StopLength is the output token limit cutting the reply off.
	StopLength StopReason = "length"
	// StopToolCalls is the model waiting for the results of its tool
	// calls.
	StopToolCalls StopReason = "tool_calls"
	// StopRefusal is the model declining the request.
	StopRefusal StopReason = "refusal"
)

// Response is a finished model call.
type Response struct {
	Text      string
	Reasoning string
	ToolCalls []ToolCall
	Usage     Usage
	// StopReason is the provider's finish reason, normalized to one of
	// the Stop constants or the raw value.
	StopReason StopReason
	// Native is the provider's encoding of the reply; see Message.Native.
	Native any
}
