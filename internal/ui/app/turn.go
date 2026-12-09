package app

import (
	"strings"
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2"
)

// send starts a turn with the composer's content.
func (a *App) send(text string, atts []store.Attachment) {
	text = strings.TrimSpace(text)
	if text == "" && len(atts) == 0 {
		return
	}
	ref := a.currentModel()
	if ref.IsZero() {
		a.openModelSheet()
		a.toast(giode.ToastInfo, tr("Choose a model to start"))
		return
	}
	c := a.current
	if c == nil {
		c = &store.Conversation{
			ID:        store.NewID(),
			Created:   time.Now(),
			Model:     ref,
			Mode:      a.draft.mode,
			AgentID:   a.draft.agentID,
			WebSearch: a.draft.web,
			Depth:     a.draft.depth,
			Thinking:  a.settings.Thinking,
		}
		c.Title = titleFromText(text)
		a.convs = append([]*store.Conversation{c}, a.convs...)
		a.current = c
	}
	if a.isRunning(c) {
		return
	}
	c.Messages = append(c.Messages, &store.Message{
		ID: store.NewID(), Role: llm.RoleUser, Created: time.Now(), Text: text, Attachments: atts,
	})
	c.Touch()
	store.SortConversations(a.convs)
	a.chat.jumpToBottom = true
	a.startTurn(c)
}
