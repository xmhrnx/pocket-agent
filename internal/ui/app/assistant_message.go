package app

import (
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/ui/chattext"
	"github.com/mehran9675/pocket-agent/internal/ui/media"
	"strconv"

	"github.com/mehran9675/pocket-agent/internal/store"
)

// awaitingApproval reports whether a tool call in m waits for the user.
func awaitingApproval(m *store.Message) bool {
	for _, b := range m.Blocks {
		if b.Tool != nil && b.Tool.Status == store.ToolPending {
			return true
		}
	}
	return false
}

// textPart is a piece of a reply's text block: a chunk of Markdown or a
// media line, with its row key and, for text, its content token.
type textPart struct {
	media.Part
	key, token string
}

// textPartsEntry caches one text block's parts; used marks it as shown
// this frame.
type textPartsEntry struct {
	text  string
	parts []textPart
	used  bool
}

// textParts splits text block i of message id into chunks and media.
// The split is kept while the text is unchanged, so only a block that
// is streaming is split and hashed again on each frame.
func (a *App) textParts(id string, i int, text string) []textPart {
	k := id + "/" + strconv.Itoa(i)
	e := a.textCache[k]
	if e == nil || e.text != text {
		e = &textPartsEntry{text: text}
		for j, chunk := range chattext.SplitMarkdown(text, chattext.ChunkSize) {
			for n, part := range media.Split(chunk) {
				p := textPart{Part: part, key: fmt.Sprintf("t%d/%d/%d", i, j, n)}
				if part.Kind == "" {
					p.token = chattext.Token(part.Text)
				}
				e.parts = append(e.parts, p)
			}
		}
		if a.textCache == nil {
			a.textCache = map[string]*textPartsEntry{}
		}
		a.textCache[k] = e
	}
	e.used = true
	return e.parts
}

// pruneTextParts drops the cached text no row used since the last call.
func (a *App) pruneTextParts() {
	for k, e := range a.textCache {
		if !e.used {
			delete(a.textCache, k)
			continue
		}
		e.used = false
	}
}
