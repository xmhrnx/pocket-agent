package docs

import (
	"bytes"

	"github.com/mehran9675/pocket-agent/internal/docs/textutil"
	"golang.org/x/net/html"
)

// HTMLText extracts a page's title and readable text as light
// Markdown: headings, paragraphs, list items, code blocks and table
// rows, with navigation, scripts, styles and forms dropped.
func HTMLText(data []byte) (title, text string) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return "", string(data)
	}
	w := &htmlWriter{root: findMain(doc)}
	w.walk(w.root, false)
	return findTitle(doc), textutil.CollapseBlankLines(w.b.String())
}
