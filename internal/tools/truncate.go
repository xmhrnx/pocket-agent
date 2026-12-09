package tools

import (
	"fmt"
)

// truncate shortens s to n runes, noting the cut.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + fmt.Sprintf("\n\n[... truncated, %d more characters]", len(r)-n)
}
