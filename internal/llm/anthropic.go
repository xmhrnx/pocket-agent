package llm

import (
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Anthropic talks to the Claude Messages API through the official SDK.
type Anthropic struct {
	APIKey string
	// BaseURL overrides the API endpoint (a gateway or proxy).
	BaseURL string
}

func (p *Anthropic) client() anthropic.Client {
	opts := []option.RequestOption{
		// A phone app must not pick up a developer's environment.
		option.WithoutEnvironmentDefaults(),
		option.WithAPIKey(p.APIKey),
		option.WithHTTPClient(httpClient),
		option.WithMaxRetries(2),
	}
	if p.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(p.BaseURL))
	}
	return anthropic.NewClient(opts...)
}
