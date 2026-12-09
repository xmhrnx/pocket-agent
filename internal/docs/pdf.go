package docs

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

// PDFText extracts the text of a PDF, page by page. The PDF library
// panics on some malformed files; that is returned as an error.
func PDFText(data []byte) (text string, pages int, err error) {
	defer func() {
		if r := recover(); r != nil {
			text, pages, err = "", 0, fmt.Errorf("can't read the PDF: %v", r)
		}
	}()
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", 0, fmt.Errorf("can't read the PDF: %w", err)
	}
	var b strings.Builder
	n := r.NumPage()
	for i := 1; i <= n; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		pt, err := pageText(p)
		if err != nil || strings.TrimSpace(pt) == "" {
			continue
		}
		fmt.Fprintf(&b, "--- page %d ---\n%s\n", i, strings.TrimSpace(pt))
	}
	out := b.String()
	if strings.TrimSpace(out) == "" {
		return "", n, errors.New("the PDF has no extractable text (it may be a scan)")
	}
	return out, n, nil
}

// pageText rebuilds lines from positioned glyphs, which reads better
// than the library's raw content stream order.
func pageText(p pdf.Page) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("malformed page: %v", r)
		}
	}()
	rows, err := p.GetTextByRow()
	if err != nil || len(rows) == 0 {
		return p.GetPlainText(nil)
	}
	var b strings.Builder
	for _, row := range rows {
		sort.Slice(row.Content, func(i, j int) bool { return row.Content[i].X < row.Content[j].X })
		var lastX, lastW float64
		for i, t := range row.Content {
			if i > 0 && t.X-(lastX+lastW) > t.FontSize*0.2 {
				b.WriteByte(' ')
			}
			b.WriteString(t.S)
			lastX, lastW = t.X, t.W
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}
