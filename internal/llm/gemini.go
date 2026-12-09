package llm

import (
	"strings"
)

// Gemini talks to Google's Generative Language API.
type Gemini struct {
	APIKey  string
	BaseURL string // defaults to https://generativelanguage.googleapis.com/v1beta
}

func (p *Gemini) base() string {
	if p.BaseURL != "" {
		return strings.TrimRight(p.BaseURL, "/")
	}
	return "https://generativelanguage.googleapis.com/v1beta"
}
