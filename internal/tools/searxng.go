package tools

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

func searchSearXNG(ctx context.Context, cfg SearchConfig, q string, n int) ([]Source, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("set your SearXNG instance URL in Settings → Web search")
	}
	u := strings.TrimRight(cfg.BaseURL, "/") + "/search?format=json&q=" + url.QueryEscape(q)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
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
	for i, r := range out.Results {
		if i >= n {
			break
		}
		res = append(res, Source{Title: r.Title, URL: r.URL, Snippet: r.Content})
	}
	return res, nil
}
