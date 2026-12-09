package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/mehran9675/pocket-agent/internal/store"
)

// SystemPromptInput feeds SystemPrompt.
type SystemPromptInput struct {
	Instructions string // the user's custom instructions
	Override     string // per-conversation system prompt
	Memory       []string
	Agent        *store.Agent
	Mode         store.Mode
	WebSearch    bool
	HasTools     bool
	Local        bool
	Workspace    []string // existing workspace files
	// MaxSteps and TokenBudget are the run's limits, stated so the
	// model can pace itself; 0 leaves them out.
	MaxSteps    int
	TokenBudget int
	// Skills are the enabled skills, each a name and when to use it.
	Skills [][2]string
	// SSHHosts are the hosts ssh_run reaches, each a name and user@host.
	SSHHosts [][2]string
	// Prompts are the user's rewritten system prompts.
	Prompts Prompts
	// Summary condenses the conversation before the messages sent.
	Summary string
}

// SystemPrompt composes the system prompt for a turn.
func SystemPrompt(in SystemPromptInput) string {
	var b strings.Builder
	now := time.Now()
	switch {
	case in.Override != "":
		b.WriteString(in.Override)
	case in.Agent != nil:
		b.WriteString(in.Agent.Instructions)
	default:
		b.WriteString(in.Prompts.Get(PromptChat))
	}
	fmt.Fprintf(&b, "\n\nCurrent date: %s.", now.Format("Monday, 2 January 2006, 15:04 MST"))
	if in.WebSearch || in.Mode == store.ModeAgent {
		b.WriteString(" Your training data has a cutoff; use web_search for anything that may have changed, and cite sources as markdown links.")
	}
	if in.Mode == store.ModeAgent {
		b.WriteString("\n\n" + in.Prompts.Get(PromptAgent))
		if len(in.Workspace) > 0 {
			b.WriteString("\n\nCurrent workspace files: " + strings.Join(in.Workspace, ", ") + ".")
		}
		var limits []string
		if in.MaxSteps > 0 {
			limits = append(limits, fmt.Sprintf("at most %d steps", in.MaxSteps))
		}
		if in.TokenBudget > 0 {
			limits = append(limits, fmt.Sprintf("about %dk tokens", in.TokenBudget/1000))
		}
		if len(limits) > 0 {
			b.WriteString("\n\nLimits: " + strings.Join(limits, " and ") + " for this task; aim to finish well within them. " +
				"If you reach a limit, the user decides whether you continue or write up what you have.")
		}
	}
	if len(in.Skills) > 0 {
		b.WriteString("\n\n# Skills\nThe user installed these skills. When a task matches one, call use_skill with its name " +
			"before starting and follow its instructions; read_skill_file opens files it refers to.\n")
		for _, s := range in.Skills {
			b.WriteString("- " + s[0] + ": " + s[1] + "\n")
		}
	}
	if len(in.SSHHosts) > 0 {
		b.WriteString("\n\n# SSH hosts\nssh_run reaches these computers the user saved:\n")
		for _, h := range in.SSHHosts {
			b.WriteString("- " + h[0] + " (" + h[1] + ")\n")
		}
	}
	if in.Instructions != "" {
		b.WriteString("\n\n# The user's custom instructions\n" + in.Instructions)
	}
	if len(in.Memory) > 0 {
		b.WriteString("\n\n# What you remember about the user\n")
		for _, f := range in.Memory {
			b.WriteString("- " + f + "\n")
		}
		b.WriteString("Use these naturally when relevant; don't recite them.")
	}
	if in.Summary != "" {
		b.WriteString("\n\n# Earlier in this conversation\nThe start of this conversation was condensed to save context:\n" + in.Summary)
	}
	return b.String()
}
