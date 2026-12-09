package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// searchOverride and fetchOverride replace the network in the devmock
// build, which drives the UI offline.
var (
	searchOverride func(query string, n int) ([]Source, error)
	fetchOverride  func(url string) (*Page, error)
)

// Search runs a web search with cfg.
func Search(ctx context.Context, cfg SearchConfig, query string, n int) ([]Source, error) {
	if n <= 0 {
		n = 6
	}
	if searchOverride != nil {
		return searchOverride(query, n)
	}
	switch cfg.Engine {
	case SearchBrave:
		return searchBrave(ctx, cfg, query, n)
	case SearchTavily:
		return searchTavily(ctx, cfg, query, n)
	case SearchSearXNG:
		return searchSearXNG(ctx, cfg, query, n)
	default:
		return searchDuckDuckGo(ctx, query, n)
	}
}

func doJSON(req *http.Request, out any) error {
	req.Header.Set("Accept", "application/json")
	resp, err := webClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("search failed: HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
