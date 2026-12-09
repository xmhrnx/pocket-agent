package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

func readAttachmentTool() *Tool {
	return &Tool{
		Name:        ToolReadAttachment,
		Title:       "Read attachment",
		Icon:        "paperclip",
		Group:       "Files",
		Description: "Read more of a document the user attached to this conversation (the prompt only includes the beginning of long ones). Pages through the text with offset.",
		Schema:      object(map[string]any{"name": str("The attachment's file name."), "offset": integer("Character offset to start at.")}, "name"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Name   string `json:"name"`
				Offset int    `json:"offset"`
			}
			_ = json.Unmarshal(raw, &a)
			if env == nil || env.Attachments == nil {
				return Errorf("no attachments")
			}
			var names []string
			for _, att := range env.Attachments() {
				names = append(names, att.Name)
				if !strings.EqualFold(att.Name, a.Name) {
					continue
				}
				text := []rune(att.Text)
				if a.Offset > 0 && a.Offset < len(text) {
					text = text[a.Offset:]
				}
				const page = 16000
				if len(text) > page {
					return Result{Text: string(text[:page]) + fmt.Sprintf("\n\n[... %d more characters; continue with offset=%d]", len(text)-page, a.Offset+page)}
				}
				return Result{Text: string(text)}
			}
			return Errorf("no attachment named %q; attachments: %s", a.Name, strings.Join(names, ", "))
		},
	}
}
