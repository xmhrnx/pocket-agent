package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

func planTool() *Tool {
	return &Tool{
		Name:  ToolUpdatePlan,
		Title: "Plan",
		Icon:  "list-checks",
		Group: "Agent",
		Description: "Create or update your step-by-step plan for a multi-step task; the user sees it as a live checklist. " +
			"Send the whole list each time with each step's status: pending, in_progress or completed. Keep one step in_progress.",
		Schema: object(map[string]any{
			"steps": map[string]any{
				"type":        "array",
				"description": "The full plan.",
				"items": object(map[string]any{
					"step":   str("Short imperative description."),
					"status": map[string]any{"type": "string", "enum": []string{"pending", "in_progress", "completed"}},
				}, "step", "status"),
			},
		}, "steps"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Steps []PlanItem `json:"steps"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return Errorf("steps must be a list of {step, status}")
			}
			if env != nil && env.OnPlan != nil {
				env.OnPlan(a.Steps)
			}
			done := 0
			for _, s := range a.Steps {
				if s.Status == "completed" {
					done++
				}
			}
			return Result{Text: fmt.Sprintf("Plan updated (%d/%d done).", done, len(a.Steps))}
		},
	}
}
