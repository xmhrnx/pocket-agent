package llm

import (
	"errors"
)

// APIError is a non-2xx answer from a provider.
type APIError struct {
	Provider string
	Status   int
	Message  string
}

// Error returns the provider name and the message.
func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = "request failed"
	}
	return e.Provider + ": " + msg
}

// ErrNoAPIKey is returned when a provider needs a key that isn't set.
var ErrNoAPIKey = errors.New("no API key configured for this provider")
