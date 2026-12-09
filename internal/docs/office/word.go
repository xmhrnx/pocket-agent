package office

import (
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/docs/textutil"
	"strings"
)

func WordText(data []byte) (string, error) {
	z, err := openZip(data)
	if err != nil {
		return "", fmt.Errorf("can't read the document: %w", err)
	}
	part, err := readZipFile(z, "word/document.xml")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	ooxmlText(part, "t", "p", &b)
	return textutil.CollapseBlankLines(b.String()), nil
}
