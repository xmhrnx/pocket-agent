package tools

import (
	"context"
	"encoding/json"
)

func forgetTool() *Tool {
	return &Tool{
		Name:        ToolForget,
		Title:       "Forget",
		Icon:        "brain",
		Group:       "Memory",
		Description: "Remove a fact from long-term memory when the user asks you to forget it or it's no longer true.",
		Schema:      object(map[string]any{"fact": str("The fact to remove, as stored.")}, "fact"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Fact string `json:"fact"`
			}
			_ = json.Unmarshal(raw, &a)
			if env == nil || env.Memory == nil {
				return Errorf("memory is turned off")
			}
			if !env.Memory.Forget(a.Fact) {
				return Errorf("no such memory")
			}
			return Result{Text: "Forgotten."}
		},
	}
}
