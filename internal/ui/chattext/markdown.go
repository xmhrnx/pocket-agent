// Package chattext prepares message text for incremental rendering.
package chattext

import "strings"

// ChunkSize is the length long text is split at for rendering. Each
// chunk is its own memo, so touching or streaming into one part of a
// long reply re-lays out only that part: giode rebuilds a memo on every
// frame the pointer is over it.
const ChunkSize = 2000

// SplitMarkdown splits Markdown into chunks of about size bytes at blank
// lines outside fenced code blocks, so each chunk renders on its own as
// the whole would. Text with no blank line for 3*size bytes is split at
// a line break instead (a paragraph that long gains a break).
func SplitMarkdown(s string, size int) []string {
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
