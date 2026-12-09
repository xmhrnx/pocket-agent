package chattext

import (
	"hash/fnv"
	"io"
	"strconv"
)

// Token identifies a chunk's content for row height caching.
func Token(s string) string {
	h := fnv.New64a()
	_, _ = io.WriteString(h, s) // a hash never fails to write
	return strconv.FormatUint(h.Sum64(), 36)
}
