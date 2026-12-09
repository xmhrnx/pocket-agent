package tools

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

func searchBrave(ctx context.Context, cfg SearchConfig, q string, n int) ([]Source, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Brave Search needs an API key (Settings → Web search)") //nolint:staticcheck // ST1005: starts with a name
	}
	u := "https://api.search.brave.com/res/v1/web/search?count=" + strconv.Itoa(n) + "&q=" + url.QueryEscape(q)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("X-Subscription-Token", cfg.APIKey)
	var out struct {
		Web struct {
			Results []struct {
				Title       string `json:"title"`
				URL         string `json:"url"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}
	if err := doJSON(req, &out); err != nil {
		return nil, err
	}
	var res []Source
	for _, r := range out.Web.Results {
		res = append(res, Source{Title: stripTags(r.Title), URL: r.URL, Snippet: stripTags(r.Description)})
	}
	return res, nil
}
