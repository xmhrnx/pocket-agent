package tools

import (
	"strings"

	"golang.org/x/net/html"
)

func stripTags(s string) string {
	if !strings.Contains(s, "<") {
		return html.UnescapeString(s)
	}
	n, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return s
	}
	return nodeText(n)
}
