package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

func fetchTool() *Tool {
	return &Tool{
		Name:        ToolFetchURL,
		Title:       "Read web page",
		Icon:        "link",
		Group:       "Web",
		Description: "Download a web page (HTML, PDF, text or JSON) and return its readable text. Long pages are paged: pass offset to continue.",
		Schema: object(map[string]any{
			"url":    str("The http(s) URL to read."),
			"offset": integer("Character offset to start from, for continuing a long page (default 0)."),
		}, "url"),
		Run: func(ctx context.Context, _ *Env, raw json.RawMessage) Result {
			var a struct {
				URL    string `json:"url"`
				Offset int    `json:"offset"`
			}
			if err := json.Unmarshal(raw, &a); err != nil || a.URL == "" {
				return Errorf("url is required")
			}
			p, err := Fetch(ctx, a.URL)
			if err != nil {
				return Errorf("couldn't read %s: %v", a.URL, err)
			}
			text := []rune(p.Text)
			if a.Offset > 0 && a.Offset < len(text) {
				text = text[a.Offset:]
			}
			const page = 12000
			body := string(text)
			more := ""
			if len(text) > page {
				body = string(text[:page])
				more = fmt.Sprintf("\n\n[... %d more characters; call fetch_url again with offset=%d]", len(text)-page, a.Offset+page)
			}
			return Result{
				Text:    fmt.Sprintf("Title: %s\nURL: %s\n\n%s%s", p.Title, p.URL, body, more),
				Sources: []Source{{Title: p.Title, URL: p.URL}},
			}
		},
	}
}
