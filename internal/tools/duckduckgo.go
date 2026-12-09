package tools

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// searchDuckDuckGo reads DuckDuckGo's HTML results page; it needs no
// key, which makes it the default.
func searchDuckDuckGo(ctx context.Context, q string, n int) ([]Source, error) {
	form := url.Values{"q": {q}, "kl": {"wt-wt"}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://html.duckduckgo.com/html/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)
	resp, err := webClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("search failed: HTTP %d", resp.StatusCode)
	}
	doc, err := html.Parse(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var res []Source
	var cur *Source
	var walk func(*html.Node)
	walk = func(nd *html.Node) {
		if len(res) >= n {
			return
		}
		if nd.Type == html.ElementNode {
			class := attrOf(nd, "class")
			switch {
			case nd.DataAtom == atom.A && strings.Contains(class, "result__a"):
				href := ddgTarget(attrOf(nd, "href"))
				if strings.Contains(href, "duckduckgo.com/y.js") {
					// sponsored
					cur = nil
					return
				}
				res = append(res, Source{Title: nodeText(nd), URL: href})
				cur = &res[len(res)-1]
				return
			case strings.Contains(class, "result__snippet") && cur != nil:
				cur.Snippet = nodeText(nd)
				return
			}
		}
		for c := nd.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if len(res) == 0 {
		return nil, errors.New("no results (DuckDuckGo may be rate limiting - try again, or pick another engine in Settings)")
	}
	return res, nil
}

// ddgTarget unwraps a result link from DuckDuckGo's redirect.
func ddgTarget(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	if target := u.Query().Get("uddg"); target != "" {
		return target
	}
	if strings.HasPrefix(href, "//") {
		return "https:" + href
	}
	return href
}

func attrOf(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}
