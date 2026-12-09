package llm

import (
	"maps"
	"strings"
)

// OpenAI talks to any OpenAI-compatible Chat Completions endpoint.
type OpenAI struct {
	// Name labels errors ("OpenAI", "OpenRouter", "Ollama", ...).
	Name    string
	BaseURL string
	APIKey  string
	// Headers are sent with every request (OpenRouter's attribution
	// headers, for instance).
	Headers map[string]string
	// KeyOptional is set for local servers that need no key.
	KeyOptional bool
	// Official marks api.openai.com, which wants
	// max_completion_tokens and supports stream usage.
	Official bool
	// NoStreamUsage leaves out stream_options for servers that reject
	// it.
	NoStreamUsage bool
	// Thinking is how the server takes thinking levels.
	Thinking ThinkingStyle
}

func (p *OpenAI) headers() map[string]string {
	h := map[string]string{}
	maps.Copy(h, p.Headers)
	if p.APIKey != "" {
		h["Authorization"] = "Bearer " + p.APIKey
	}
	return h
}

func (p *OpenAI) base() string { return strings.TrimRight(p.BaseURL, "/") }
