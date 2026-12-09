package tools

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

func searchTavily(ctx context.Context, cfg SearchConfig, q string, n int) ([]Source, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Tavily needs an API key (Settings → Web search)") //nolint:staticcheck // ST1005: starts with a name
	}
	body, _ := json.Marshal(map[string]any{"query": q, "max_results": n, "search_depth": "basic"})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.tavily.com/search", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	var out struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := doJSON(req, &out); err != nil {
		return nil, err
	}
	var res []Source
	for _, r := range out.Results {
		res = append(res, Source{Title: r.Title, URL: r.URL, Snippet: r.Content})
	}
	return res, nil
}
