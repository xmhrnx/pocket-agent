package app

import (
	"context"

	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// needsApproval reports, for a run of agent ag (nil in chats), whether
// a tool call waits for the user. It runs on the run's goroutine; the
// settings and agent belong to the UI goroutine, where "always allow"
// can change them while the run goes on, so it reads them there.
func (a *App) needsApproval(ctx context.Context, ag *store.Agent) func(*tools.Tool) bool {
	return func(t *tools.Tool) bool {
		if !t.Approval {
			return false
		}
		needs := true
		err := a.win.RunOnUI(ctx, func() {
			needs = !a.settings.AutoApprove[t.Name] && (ag == nil || !ag.AutoApprove)
		})
		return err != nil || needs
	}
}
