package agent

import (
	"context"
	"errors"
	"time"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

func (r *Run) runTool(ctx context.Context, call llm.ToolCall) (tools.Result, bool) {
	tool, ok := r.Tools.Get(call.Name)
	r.Observer.ToolCall(call, tool)
	if !ok {
		res := tools.Errorf("unknown tool %q", call.Name)
		r.Observer.ToolResult(call, res, 0)
		return res, true
	}
	needs := tool.Approval
	if r.NeedsApproval != nil {
		needs = r.NeedsApproval(tool)
	}
	if needs && r.Approve != nil && !r.Approve(ctx, call, tool) {
		r.Observer.ToolDenied(call)
		return tools.Result{}, false
	}
	r.Observer.ToolRunning(call)
	t0 := time.Now()
	tctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	res := r.Tools.Run(tctx, r.Env, call)
	cancel()
	if errors.Is(tctx.Err(), context.DeadlineExceeded) && ctx.Err() == nil {
		res = tools.Errorf("%s timed out", call.Name)
	}
	r.Observer.ToolResult(call, res, time.Since(t0))
	return res, true
}
