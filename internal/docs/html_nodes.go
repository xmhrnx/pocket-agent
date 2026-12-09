package docs

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hidden(n *html.Node) bool {
	if attr(n, "aria-hidden") == "true" || attr(n, "hidden") != "" {
		return true
	}
	st := strings.ReplaceAll(attr(n, "style"), " ", "")
	if strings.Contains(st, "display:none") {
		return true
	}
	role := attr(n, "role")
	return role == "navigation" || role == "banner" || role == "contentinfo"
}

// findMain returns <main> or <article> when the page has one, else
// <body>.
func findMain(doc *html.Node) *html.Node {
	var mainEl, article, body *html.Node
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch {
			case n.DataAtom == atom.Main && mainEl == nil:
				mainEl = n
			case n.DataAtom == atom.Article && article == nil:
				article = n
			case n.DataAtom == atom.Body && body == nil:
				body = n
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	switch {
	case mainEl != nil:
		return mainEl
	case article != nil:
		return article
	case body != nil:
		return body
	}
	return doc
}

func findTitle(doc *html.Node) string {
	var title string
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if title != "" {
			return
		}
		if n.Type == html.ElementNode && n.DataAtom == atom.Title && n.FirstChild != nil {
			title = strings.TrimSpace(n.FirstChild.Data)
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return title
}
