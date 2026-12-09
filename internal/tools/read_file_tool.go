package tools

import (
	"context"
	"encoding/json"
)

func readFileTool() *Tool {
	return &Tool{
		Name:        ToolReadFile,
		Title:       "Read file",
		Icon:        "file-text",
		Group:       groupWorkspace,
		Description: "Read a text file from the agent workspace. Long files are paged with offset (in characters).",
		Schema:      object(map[string]any{"path": str("Path relative to the workspace."), "offset": integer("Character offset to start at.")}, "path"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Path   string `json:"path"`
				Offset int    `json:"offset"`
			}
			_ = json.Unmarshal(raw, &a)
			b, err := readWorkspaceFile(env, a.Path)
			if err != nil {
				return Errorf("can't read %s: %v", a.Path, err)
			}
			text := []rune(string(b))
			if a.Offset > 0 && a.Offset < len(text) {
				text = text[a.Offset:]
			}
			return Result{Text: truncate(string(text), 16000)}
		},
	}
}
