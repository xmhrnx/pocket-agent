package docs

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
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
	return findTitle(doc), collapseBlankLines(w.b.String())
}

// htmlWriter renders the readable part of a page, from root down.
type htmlWriter struct {
	root *html.Node
	b    strings.Builder
}

// walk writes n; pre keeps whitespace, inside <pre>.
func (w *htmlWriter) walk(n *html.Node, pre bool) {
	switch n.Type {
	case html.TextNode:
		w.text(n.Data, pre)
	case html.ElementNode:
		if !w.skipped(n) {
			w.element(n, pre)
		}
	default:
		w.children(n, pre)
	}
}

func (w *htmlWriter) children(n *html.Node, pre bool) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w.walk(c, pre)
	}
}

// skipped reports whether element n is page chrome, code, a form or
// hidden.
func (w *htmlWriter) skipped(n *html.Node) bool {
	switch n.DataAtom {
	case atom.Script, atom.Style, atom.Noscript, atom.Svg, atom.Nav, atom.Footer,
		atom.Form, atom.Button, atom.Iframe, atom.Template, atom.Select, atom.Aside:
		return true
	case atom.Header:
		return n != w.root || hidden(n)
	default:
		return hidden(n)
	}
}

// text writes a text node, collapsing its whitespace outside <pre>.
func (w *htmlWriter) text(data string, pre bool) {
	if pre {
		w.b.WriteString(data)
		return
	}
	s := strings.Join(strings.Fields(data), " ")
	if s == "" {
		if strings.ContainsAny(data, " \n\t") {
			w.space()
		}
		return
	}
	if data[0] == ' ' || data[0] == '\n' {
		w.space()
	}
	w.b.WriteString(s)
	if last := data[len(data)-1]; last == ' ' || last == '\n' {
		w.b.WriteByte(' ')
	}
}

// space separates words, unless the text so far ends in a space or a
// line break.
func (w *htmlWriter) space() {
	s := w.b.String()
	if s != "" && !strings.HasSuffix(s, " ") && !strings.HasSuffix(s, "\n") {
		w.b.WriteByte(' ')
	}
}

// element writes an element: block elements on their own lines with
// their Markdown prefix, others inline.
func (w *htmlWriter) element(n *html.Node, pre bool) {
	block := ""
	switch n.DataAtom {
	case atom.H1:
		block = "# "
	case atom.H2:
		block = "## "
	case atom.H3:
		block = "### "
	case atom.H4, atom.H5, atom.H6:
		block = "#### "
	case atom.Li:
		block = "- "
	case atom.P, atom.Div, atom.Section, atom.Article, atom.Blockquote, atom.Tr, atom.Dt, atom.Dd, atom.Figcaption, atom.Table:
		block = "\n"
	case atom.Br:
		w.b.WriteByte('\n')
		return
	case atom.Pre:
		w.b.WriteString("\n```\n")
		w.children(n, true)
		w.b.WriteString("\n```\n")
		return
	case atom.Td, atom.Th:
		w.children(n, pre)
		w.b.WriteString(" | ")
		return
	case atom.Img:
		if alt := attr(n, "alt"); alt != "" {
			w.b.WriteString("[image: " + alt + "]")
		}
		return
	default:
		w.children(n, pre)
		return
	}
	ensureNewline(&w.b)
	if block != "\n" {
		w.b.WriteString(block)
	}
	w.children(n, pre)
	ensureNewline(&w.b)
}

func ensureNewline(b *strings.Builder) {
	s := b.String()
	if len(s) > 0 && !strings.HasSuffix(s, "\n") {
		b.WriteByte('\n')
	}
}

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
