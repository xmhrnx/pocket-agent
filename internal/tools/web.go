package tools

import (
	"net/http"
	"time"
)

// SearchEngine names a web search backend.
type SearchEngine string

// The search engines; DuckDuckGo needs no key and is the default.
const (
	SearchDuckDuckGo SearchEngine = "duckduckgo"
	SearchBrave      SearchEngine = "brave"
	SearchTavily     SearchEngine = "tavily"
	SearchSearXNG    SearchEngine = "searxng"
)

// SearchConfig selects and configures web search.
type SearchConfig struct {
	Engine SearchEngine `json:"engine"`
	APIKey string       `json:"apiKey,omitempty"`
	// BaseURL is the SearXNG instance.
	BaseURL string `json:"baseURL,omitempty"`
}

var webClient = &http.Client{Timeout: 25 * time.Second}
