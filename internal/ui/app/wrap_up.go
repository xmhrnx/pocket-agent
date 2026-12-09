package app

import (
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// wrapUpPrompt asks a paused agent for its results.
const wrapUpPrompt = "Stop here and write up your results now from what you have so far. Don't call any more tools; say briefly what is left undone."

// wrapUp asks the paused agent in c to finish with what it has.
func (a *App) wrapUp(c *store.Conversation) {
	if a.isRunning(c) {
		return
	}
	c.Messages = append(c.Messages, &store.Message{
		ID: store.NewID(), Role: llm.RoleUser, Created: time.Now(), Text: wrapUpPrompt, WrapUp: true,
	})
	c.Touch()
	a.chat.jumpToBottom = true
	a.startTurn(c)
}

func hasTool(set *tools.Set, name string) bool {
	_, ok := set.Get(name)
	return ok
}
