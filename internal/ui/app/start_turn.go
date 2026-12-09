package app

import (
	"context"
	"github.com/mehran9675/pocket-agent/internal/agent/research"
	"time"

	"github.com/mehran9675/pocket-agent/internal/agent"
	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// startTurn appends an assistant message and runs the model for c.
func (a *App) startTurn(c *store.Conversation) {
	ref := c.Model
	if ref.IsZero() {
		ref = a.currentModel()
		c.Model = ref
	}
	prov, info, err := a.resolve(ref)
	name, _ := a.modelLabel(ref)
	msg := &store.Message{ID: store.NewID(), Role: llm.RoleAssistant, Created: time.Now(), Model: name, Streaming: true}
	c.Messages = append(c.Messages, msg)
	c.Touch()
	if err != nil {
		msg.Streaming = false
		msg.Error = tr(agent.FriendlyError(err))
		a.st.SaveConversation(c)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	rs := &runState{cancel: cancel, approvals: map[string]chan bool{}}
	a.runs[c.ID] = rs
	a.runStarted(ref)
	a.st.SaveConversation(c)

	obs := &observer{a: a, c: c, m: msg, rs: rs}
	thinking := c.Thinking
	if !a.modelThinks(ref) {
		thinking = llm.ThinkingAuto
	}
	started := time.Now()
	firstTurn := len(c.Messages) <= 2

	switch c.Mode {
	case store.ModeResearch:
		question := ""
		if n := len(c.Messages); n >= 2 {
			question = c.Messages[n-2].Text
		}
		msg.Research = &store.Research{Phase: store.PhasePlanning, Started: started}
		r := &research.Runner{
			Provider: prov, Model: ref.Model, Question: question, Context: priorContext(c.Messages[:max(0, len(c.Messages)-2)]),
			Depth: c.Depth, Search: a.settings.Search, Observer: obs,
			Small: ref.Provider == store.LocalProviderID, Thinking: thinking,
			Prompts: agent.Prompts(a.settings.Prompts),
		}
		go func() {
			err := r.Run(ctx)
			a.Post(func() { a.finishTurn(c, msg, rs, err, started, firstTurn, prov, ref) })
		}()
	default:
		ag := a.agentByID(c.AgentID)
		if c.Mode != store.ModeAgent {
			ag = nil
		}
		set := a.toolSet(c, ag)
		env := a.turnEnv(c, obs)
		var memory []string
		if a.settings.MemoryEnabled {
			memory = a.st.All()
		}
		maxSteps := 10
		if ag != nil {
			maxSteps = ag.MaxSteps
		}
		prompts := agent.Prompts(a.settings.Prompts)
		from, summary := summaryFrom(c)
		sysIn := agent.SystemPromptInput{
			Instructions: a.settings.Instructions,
			Override:     c.System,
			Memory:       memory,
			Agent:        ag,
			Mode:         c.Mode,
			WebSearch:    c.WebSearch,
			HasTools:     set.Len() > 0,
			Local:        ref.Provider == store.LocalProviderID,
			Workspace:    a.workspaceFiles(c),
			MaxSteps:     maxSteps,
			TokenBudget:  ag.Budget(),
			Skills:       a.skillIndex(set, info.Tools),
			SSHHosts:     a.sshHostIndex(set),
			Prompts:      prompts,
		}
		if !info.Tools {
			set = tools.NewSet()
		}
		run := &agent.Run{
			Provider: prov, Model: ref.Model,
			Tools: set, Env: env, MaxSteps: maxSteps, TokenBudget: ag.Budget(),
			Reasoning:     a.settings.ShowReasoning && info.Reasoning,
			Thinking:      thinking,
			Observer:      obs,
			Prompts:       prompts,
			NeedsApproval: a.needsApproval(ctx, ag),
			Approve: func(ctx context.Context, call llm.ToolCall, _ *tools.Tool) bool {
				return obs.approve(ctx, call)
			},
		}
		if ref.Provider == store.LocalProviderID {
			run.MaxTokens = a.settings.Local.MaxTokens
		}
		if n := len(c.Messages); n >= 2 && c.Messages[n-2].WrapUp {
			run.Final = true
		}
		limit := a.compressionLimit(ref)
		run.CompressAt = limit
		// Within a task every step resends the context, so agents
		// condense earlier, keeping a budget good for several steps.
		if b := ag.Budget(); limit > 0 && c.Mode == store.ModeAgent && b > 0 {
			run.CompressAt = min(limit, max(b/8, 16000))
		}
		msgs := append([]*store.Message(nil), c.Messages[:len(c.Messages)-1]...)
		go func() {
			run.Messages, sysIn.Summary = a.compressHistory(ctx, c, msg, prov, ref.Model, info.Vision, msgs, from, summary, prompts, limit, obs)
			run.System = agent.SystemPrompt(sysIn)
			_, err := run.Execute(ctx)
			a.Post(func() { a.finishTurn(c, msg, rs, err, started, firstTurn, prov, ref) })
		}()
	}
}
