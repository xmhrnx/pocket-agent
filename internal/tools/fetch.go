package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/docs"
)

// Page is a fetched web page.
type Page struct {
	URL   string
	Title string
	Text  string
}

// Fetch downloads a URL and extracts its readable text.
func Fetch(ctx context.Context, rawURL string) (*Page, error) {
	if fetchOverride != nil {
		return fetchOverride(rawURL)
	}
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("not a web URL: %s", rawURL)
	}
	if err := publicHost(ctx, u.Hostname()); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/pdf,text/plain,application/json;q=0.9,*/*;q=0.5")
	resp, err := fetchClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	ct := resp.Header.Get("Content-Type")
	page := &Page{URL: resp.Request.URL.String()}
	switch {
	case strings.Contains(ct, "pdf"):
		page.Text, _, err = docs.PDFText(data)
		if err != nil {
			return nil, err
		}
		page.Title = u.Path
	case strings.Contains(ct, "html") || ct == "":
		page.Title, page.Text = docs.HTMLText(data)
	case strings.HasPrefix(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "xml"):
		page.Text = string(data)
	default:
		return nil, fmt.Errorf("unsupported content type %s", ct)
	}
	if page.Title == "" {
		page.Title = u.Host
	}
	return page, nil
}
