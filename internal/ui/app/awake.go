package app

import (
	"strings"

	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/system/power"

	"github.com/xmhrnx/giode/v2/system/haptic"

	"github.com/mehran9675/pocket-agent/internal/store"
)

// Backgrounded records that the app left the screen. Called from
// Config.OnBackground, which may run off the UI goroutine.
func (a *App) Backgrounded() { a.inBackground.Store(true) }

// Foregrounded records that the app is shown again.
func (a *App) Foregrounded() { a.inBackground.Store(false) }

// runStarted keeps the device awake for the first active run: the
// screen stays on while a model runs on the device, and the system is
// asked to let the run finish if the app leaves the screen.
func (a *App) runStarted(ref store.ModelRef) {
	if ref.Provider == store.LocalProviderID {
		a.localRuns++
		if a.localRuns == 1 {
			_ = power.KeepScreenOn(a.win, true)
		}
	}
	if len(a.runs) == 1 && a.releaseAwake == nil {
		if release, err := power.KeepAlive(a.win, tr("Pocket Agent is finishing a reply")); err == nil {
			a.releaseAwake = release
		}
	}
}

// runEnded undoes runStarted and, when the app is in the background,
// tells the user the reply is ready.
func (a *App) runEnded(c *store.Conversation, msg *store.Message, ref store.ModelRef) {
	if ref.Provider == store.LocalProviderID {
		a.localRuns--
		if a.localRuns == 0 {
			_ = power.KeepScreenOn(a.win, false)
		}
	}
	if len(a.runs) == 0 && a.releaseAwake != nil {
		a.releaseAwake()
		a.releaseAwake = nil
	}
	if !a.inBackground.Load() || msg.Stopped {
		return
	}
	body := msg.Error
	if body == "" {
		body = strings.Join(strings.Fields(msg.ReplyText()), " ")
		if r := []rune(body); len(r) > 140 {
			body = string(r[:140]) + "…"
		}
	}
	title := c.Title
	if title == "" {
		title = tr("Reply ready")
	}
	// Tapping it opens the conversation; Reply answers from the
	// notification.
	go func() {
		_, _ = notification.Show(notification.Notification{
			ID: "reply/" + c.ID, Title: title, Body: body, Thread: c.ID,
			Data:    map[string]string{"conv": c.ID},
			Actions: []notification.Action{{ID: "reply", Title: tr("Reply"), Reply: true, Placeholder: tr("Message"), Foreground: true}},
		})
	}()
}

// approvalNeeded nudges the user when a tool waits for permission. In
// the background the notification's buttons answer it, so an agent can
// go on without the app being opened.
func (a *App) approvalNeeded(c *store.Conversation, t *store.ToolRun) {
	haptic.Play(haptic.Warning)
	if !a.inBackground.Load() || t == nil {
		return
	}
	_, what := a.toolMeta(t)
	go func() {
		_, _ = notification.Show(notification.Notification{
			ID: "approve/" + c.ID + "/" + t.CallID, Title: tr("Approval needed"), Body: what, Thread: c.ID,
			Data: map[string]string{"conv": c.ID, "call": t.CallID, "tool": t.Name},
			Actions: []notification.Action{
				{ID: "allow", Title: tr("Allow once")},
				{ID: "deny", Title: tr("Deny"), Destructive: true},
			},
		})
	}()
}

// notificationResponse acts on what the user did with a notification:
// a tap opens its conversation, Reply sends a message there, and Allow
// or Deny answers a tool waiting for approval. UI goroutine.
func (a *App) notificationResponse(r notification.Response) {
	var c *store.Conversation
	for _, x := range a.convs {
		if x.ID == r.Data["conv"] {
			c = x
		}
	}
	if c == nil {
		return
	}
	switch r.Action {
	case "allow", "deny":
		a.answerApproval(c, r.Data["call"], r.Data["tool"], r.Action == "allow", false)
	case "reply":
		a.openConversation(c)
		if strings.TrimSpace(r.Reply) != "" {
			a.send(r.Reply, nil)
		}
	default:
		a.openConversation(c)
	}
}
