package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// FriendlyError turns errors into a sentence for the UI.
func FriendlyError(err error) string {
	var api *llm.APIError
	switch {
	case err == nil:
		return ""
	case errors.As(err, &api):
		return api.Error()
	case errors.Is(err, llm.ErrNoAPIKey):
		return "Add an API key for this provider in Settings → Models."
	case errors.Is(err, context.DeadlineExceeded):
		return "The request timed out."
	}
	return fmt.Sprint(err)
}
