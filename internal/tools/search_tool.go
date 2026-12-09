package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

func webSearchTool() *Tool {
	return &Tool{
		Name:  ToolWebSearch,
		Title: "Web search",
		Icon:  "globe",
		Group: "Web",
		Description: "Search the web. Returns titles, URLs and snippets. Use it for anything recent, " +
			"niche or factual you aren't sure about, then fetch_url the most promising results for detail. " +
			"Cite sources as markdown links.",
		Schema: object(map[string]any{
			"query":       str("The search query, phrased like a search engine query."),
			"max_results": integer("How many results to return (1-10, default 6)."),
		}, "query"),
		Run: func(ctx context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Query      string `json:"query"`
				MaxResults int    `json:"max_results"`
			}
			if err := json.Unmarshal(raw, &a); err != nil || strings.TrimSpace(a.Query) == "" {
				return Errorf("query is required")
			}
			n := a.MaxResults
			if n <= 0 || n > 10 {
				n = 6
			}
			var cfg SearchConfig
			if env != nil {
				cfg = env.Search
			}
			res, err := Search(ctx, cfg, a.Query, n)
			if err != nil {
				return Errorf("search failed: %v", err)
			}
			var b strings.Builder
			for i, r := range res {
				fmt.Fprintf(&b, "[%d] %s\n%s\n%s\n\n", i+1, r.Title, r.URL, r.Snippet)
			}
			return Result{Text: b.String(), Sources: res}
		},
	}
}
