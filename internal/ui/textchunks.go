package ui

import (
	"fmt"
	"hash/fnv"
	"io"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/i18n"

	"github.com/mehran9675/pocket-agent/internal/ui/theme"
)

// chunkSize is the length long text is split at for rendering. Each
// chunk is its own memo, so touching or streaming into one part of a
// long reply re-lays out only that part: giode rebuilds a memo on every
// frame the pointer is over it.
const chunkSize = 2000

// splitMarkdown splits Markdown into chunks of about size bytes at blank
// lines outside fenced code blocks, so each chunk renders on its own as
// the whole would. Text with no blank line for 3*size bytes is split at
// a line break instead (a paragraph that long gains a break).
func splitMarkdown(s string, size int) []string {
	if len(s) <= size {
		return []string{s}
	}
	var chunks []string
	start, fence := 0, ""
	lines := strings.SplitAfter(s, "\n")
	pos := 0
	for i, line := range lines {
		pos += len(line)
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			switch {
			case fence == "":
				fence = t[:3]
			case strings.HasPrefix(t, fence):
				fence = ""
			}
		}
		// Break at a blank line once the chunk is long enough, or at any
		// line in text that has no blank lines for far too long.
		if fence == "" && i+1 < len(lines) && ((pos-start >= size && t == "") || pos-start >= 3*size) {
			chunks = append(chunks, s[start:pos])
			start = pos
		}
	}
	if start < len(s) {
		chunks = append(chunks, s[start:])
	}
	return chunks
}

// splitPlain splits plain text into chunks of about size bytes at line
// breaks, or at spaces in a very long line.
func splitPlain(s string, size int) []string {
	var chunks []string
	for len(s) > size {
		cut := strings.LastIndexByte(s[:size], '\n')
		if cut < size/2 {
			cut = strings.LastIndexByte(s[:size], ' ')
		}
		if cut < size/2 {
			cut = size
			for cut < len(s) && s[cut]&0xC0 == 0x80 { // stay on a rune boundary
				cut++
			}
		}
		chunks = append(chunks, s[:cut])
		s = strings.TrimPrefix(s[cut:], "\n")
	}
	return append(chunks, s)
}

// textToken identifies a chunk's content for row height caching.
func textToken(s string) string {
	h := fnv.New64a()
	_, _ = io.WriteString(h, s) // a hash never fails to write
	return strconv.FormatUint(h.Sum64(), 36)
}

// textEnv changes with the settings that change how text lays out.
func (a *App) textEnv() string {
	return fmt.Sprintf("|%g|%d", a.settings.FontScale, i18n.Version())
}

// textSize is the body text size for replies.
func (a *App) textSize() float32 {
	scale := a.settings.FontScale
	if scale == 0 {
		scale = 1
	}
	return float32(theme.SizeBody * scale)
}
