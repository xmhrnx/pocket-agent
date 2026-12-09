package office

import (
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/docs/textutil"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var slideNum = regexp.MustCompile(`^ppt/slides/slide(\d+)\.xml$`)

func SlidesText(data []byte) (string, int, error) {
	z, err := openZip(data)
	if err != nil {
		return "", 0, fmt.Errorf("can't read the presentation: %w", err)
	}
	type slide struct {
		n    int
		name string
	}
	var slides []slide
	for _, f := range z.File {
		if m := slideNum.FindStringSubmatch(f.Name); m != nil {
			n, _ := strconv.Atoi(m[1])
			slides = append(slides, slide{n, f.Name})
		}
	}
	sort.Slice(slides, func(i, j int) bool { return slides[i].n < slides[j].n })
	var b strings.Builder
	for _, s := range slides {
		part, err := readZipFile(z, s.name)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "--- slide %d ---\n", s.n)
		ooxmlText(part, "t", "p", &b)
	}
	return textutil.CollapseBlankLines(b.String()), len(slides), nil
}
