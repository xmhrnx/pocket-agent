package tools

import (
	"context"
	"encoding/json"
)

func rememberTool() *Tool {
	return &Tool{
		Name:  ToolRemember,
		Title: "Remember",
		Icon:  "brain",
		Group: "Memory",
		Description: "Save a durable fact about the user (preferences, background, ongoing projects) to long-term memory, " +
			"available in future conversations. Only save what the user would want remembered.",
		Schema: object(map[string]any{"fact": str("One concise fact, written in the third person.")}, "fact"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Fact string `json:"fact"`
			}
			_ = json.Unmarshal(raw, &a)
			if env == nil || env.Memory == nil {
				return Errorf("memory is turned off")
			}
			if err := env.Memory.Remember(a.Fact); err != nil {
				return Errorf("%v", err)
			}
			return Result{Text: "Saved to memory."}
		},
	}
}
