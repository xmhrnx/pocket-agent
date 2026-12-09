package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/ui/format"
	"slices"
	"time"

	"github.com/mehran9675/pocket-agent/internal/agent"
	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

// saveKept saves c unless it was deleted meanwhile, which a run that
// ends after its conversation was deleted would otherwise undo. It
// reports whether c is still kept.
func (a *App) saveKept(c *store.Conversation) bool {
	if !slices.Contains(a.convs, c) {
		return false
	}
	a.st.SaveConversation(c)
	return true
}

// finishTurn records how a turn ended; UI goroutine.
func (a *App) finishTurn(c *store.Conversation, msg *store.Message, rs *runState, err error, started time.Time, firstTurn bool, prov llm.Provider, ref store.ModelRef) {
	if a.runs[c.ID] == rs {
		delete(a.runs, c.ID)
	}
	defer a.runEnded(c, msg, ref)
	msg.Streaming = false
	msg.Duration = time.Since(started)
	for i := range msg.Blocks {
		if t := msg.Blocks[i].Tool; t != nil && (t.Status == store.ToolRunning || t.Status == store.ToolPending) {
			t.Status = store.ToolCanceled
		}
	}
	switch {
	case err == nil:
	case errors.Is(err, context.Canceled):
		msg.Stopped = true
	case errors.Is(err, agent.ErrMaxSteps):
		msg.Error = tr("The agent paused after reaching its step limit. Continue to let it keep working, or wrap up to get its results now.")
		msg.Paused = true
	case errors.Is(err, agent.ErrTokenBudget):
		msg.Error = fmt.Sprintf(tr("The agent paused after using %s tokens, its budget for one task. Continue to give it another budget, or wrap up to get its results now."), format.CompactNumber(msg.Usage.InputTokens+msg.Usage.OutputTokens))
		msg.Paused = true
	default:
		msg.Error = tr(agent.FriendlyError(err))
	}
	msg.Version++
	c.Touch()
	if !a.saveKept(c) {
		return
	}
	if err == nil && firstTurn && ref.Provider != store.LocalProviderID {
		a.generateTitle(c, prov, ref)
	}
}
