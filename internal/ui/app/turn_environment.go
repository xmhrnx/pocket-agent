package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// turnEnv is what a chat or agent turn's tools work with.
func (a *App) turnEnv(c *store.Conversation, obs *observer) *tools.Env {
	env := &tools.Env{
		Search: a.settings.Search,
		Attachments: func() []tools.Attachment {
			return a.attachmentTexts(c)
		},
		OnPlan: obs.plan,
		Skills: skillServer{a.skills, a.enabledSkills()},
		Shell:  a.shellFor(a.shellHome()),
	}
	if a.settings.MemoryEnabled {
		env.Memory = a.st
	}
	if c.Mode == store.ModeAgent {
		env.Workspace = a.st.Workspace(c.ID)
		env.Shell = a.shellFor(env.Workspace)
	}
	return env
}
