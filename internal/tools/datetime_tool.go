package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

func dateTimeTool() *Tool {
	return &Tool{
		Name:        ToolCurrentDatetime,
		Title:       "Date & time",
		Icon:        "clock",
		Group:       "Compute",
		Description: "Get the current date, time, weekday and time zone of the user's device, optionally converted to another IANA time zone.",
		Schema:      object(map[string]any{"timezone": str("Optional IANA time zone, e.g. Europe/Paris.")}),
		Run: func(_ context.Context, _ *Env, raw json.RawMessage) Result {
			var a struct {
				Timezone string `json:"timezone"`
			}
			_ = json.Unmarshal(raw, &a)
			now := time.Now()
			if a.Timezone != "" {
				loc, err := time.LoadLocation(a.Timezone)
				if err != nil {
					return Errorf("unknown time zone %q", a.Timezone)
				}
				now = now.In(loc)
			}
			zone, off := now.Zone()
			return Result{Text: fmt.Sprintf("%s (%s, UTC%+.1f), ISO %s", now.Format("Monday, 2 January 2006 15:04:05"), zone, float64(off)/3600, now.Format(time.RFC3339))}
		},
	}
}
