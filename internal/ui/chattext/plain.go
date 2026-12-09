package chattext

import "strings"

// SplitPlain splits plain text into chunks of about size bytes at line
// breaks, or at spaces in a very long line.
func SplitPlain(s string, size int) []string {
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
