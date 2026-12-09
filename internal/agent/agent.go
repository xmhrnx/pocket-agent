// Package agent runs the model ↔ tool loop shared by chat, agent mode
// and deep research: stream a reply, run the tools it asks for (with
// the user's approval where needed), feed the results back, repeat.
package agent

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// Observer receives a run's progress. Methods are called on the run's
// goroutine, in order.
type Observer interface {
	// StepStart is called before each model call.
	StepStart(step int)
	Text(delta string)
	Reasoning(delta string)
	// ToolCall announces a call, before approval.
	ToolCall(call llm.ToolCall, tool *tools.Tool)
	// ToolRunning reports that an approved call started.
	ToolRunning(call llm.ToolCall)
	// ToolDenied reports that the user declined a call.
	ToolDenied(call llm.ToolCall)
	// ToolResult reports a finished call and how long it ran.
	ToolResult(call llm.ToolCall, res tools.Result, d time.Duration)
	Usage(u llm.Usage)
}

// Run is one agentic turn.
type Run struct {
	Provider llm.Provider
	Model    string
	System   string
	Messages []llm.Message
	Tools    *tools.Set
	Env      *tools.Env
	MaxSteps int
	// TokenBudget stops the run, between steps, once its model calls
	// have used this many tokens; 0 is no limit.
	TokenBudget int
	Reasoning   bool
	// Thinking sets how much reasoning models think.
	Thinking  llm.Thinking
	MaxTokens int
	// Approve decides whether a tool needing approval may run; it may
	// block (waiting for the user). Nil approves everything.
	Approve func(ctx context.Context, call llm.ToolCall, tool *tools.Tool) bool
	// CompressAt condenses the run's earlier steps into notes when a
	// request would pass this many tokens; 0 never does.
	CompressAt int
	// Prompts are the user's rewritten system prompts.
	Prompts Prompts
	// taskParts is the task message before notes were added to it.
	taskParts []llm.Part
	// Final asks for the answer in one step: tool calls in the reply
	// are dropped instead of run.
	Final bool
	// NeedsApproval overrides the tool's own Approval flag.
	NeedsApproval func(tool *tools.Tool) bool
	Observer      Observer
}

// ErrMaxSteps is returned when the run used up its steps.
var ErrMaxSteps = errors.New("stopped after reaching the step limit")

// ErrTokenBudget is returned when the run used up its token budget.
var ErrTokenBudget = errors.New("stopped after using its token budget")

// ErrRefused is returned when the model declined the request.
var ErrRefused = errors.New("the model declined to answer this request")

// Execute runs until the model answers without calling tools, the step
// limit is hit, or ctx ends. It returns the messages appended to the
// conversation.
func (r *Run) Execute(ctx context.Context) ([]llm.Message, error) {
	// No step limit: the token budget and the user end the run.
	maxSteps := r.MaxSteps
	if maxSteps <= 0 {
		maxSteps = math.MaxInt
	}
	if r.Final {
		maxSteps = 1
	}
	msgs := append([]llm.Message(nil), r.Messages...)
	start := len(msgs)
	var specs []llm.ToolSpec
	if r.Tools != nil {
		specs = r.Tools.Specs()
	}
	used := 0
	for step := range maxSteps {
		// Checked between steps, when every tool call has its result,
		// so the conversation can be continued later.
		if r.TokenBudget > 0 && used >= r.TokenBudget {
			return msgs[start:], ErrTokenBudget
		}
		r.Observer.StepStart(step)
		if r.CompressAt > 0 && EstimateTokens(r.System, CompactToolResults(msgs, keepToolResults)) > r.CompressAt {
			if out, u, ok := r.compress(ctx, msgs, start); ok {
				msgs = out // the task stays at start-1, so start holds
				used += u
			}
		}
		req := llm.Request{
			Model:     r.Model,
			System:    r.System,
			Messages:  CompactToolResults(msgs, keepToolResults),
			Tools:     specs,
			Reasoning: r.Reasoning,
			Thinking:  r.Thinking,
			MaxTokens: r.MaxTokens,
		}
		resp, err := TimedChat(ctx, r.Provider, req, func(ev llm.Event) {
			switch ev.Kind {
			case llm.EventText:
				r.Observer.Text(ev.Text)
			case llm.EventReasoning:
				r.Observer.Reasoning(ev.Text)
			case llm.EventToolCall:
				// Calls are run from the finished response.
			}
		})
		if err != nil {
			return msgs[start:], err
		}
		r.Observer.Usage(resp.Usage)
		used += spent(req, resp)
		assistant := llm.Message{Role: llm.RoleAssistant, ToolCalls: resp.ToolCalls, Native: resp.Native}
		if resp.Text != "" {
			assistant.Parts = []llm.Part{llm.TextPart(resp.Text)}
		}
		msgs = append(msgs, assistant)
		if resp.StopReason == llm.StopRefusal {
			return msgs[start:], ErrRefused
		}
		if resp.StopReason == llm.StopLength && len(resp.ToolCalls) > 0 {
			// Tool input cut off by the output limit can't be trusted.
			return msgs[start:], errors.New("the reply hit the output limit in the middle of a tool call")
		}
		if r.Final && len(resp.ToolCalls) > 0 {
			assistant.ToolCalls, assistant.Native = nil, nil
			msgs[len(msgs)-1] = assistant
			if resp.Text == "" {
				return msgs[start:], errors.New("the model tried to keep working instead of writing up its results")
			}
		}
		if len(assistant.ToolCalls) == 0 {
			return msgs[start:], nil
		}
		for _, call := range resp.ToolCalls {
			res, ran := r.runTool(ctx, call)
			if ctx.Err() != nil {
				return msgs[start:], ctx.Err()
			}
			text := res.Text
			if !ran {
				text = "The user declined this tool call. Don't retry it; continue without it or ask the user."
			}
			msgs = append(msgs, llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: call.ID,
				ToolName:   call.Name,
				Parts:      []llm.Part{llm.TextPart(text)},
				IsError:    res.IsError || !ran,
			})
		}
		// The model sees its progress against the limits, so it can
		// pace itself and wrap up before it runs out.
		last := &msgs[len(msgs)-1]
		last.Parts = []llm.Part{llm.TextPart(last.Text() + r.progress(step+1, maxSteps, used))}
	}
	return msgs[start:], ErrMaxSteps
}
