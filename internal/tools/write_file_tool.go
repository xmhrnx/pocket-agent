package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

func writeFileTool() *Tool {
	return &Tool{
		Name:        ToolWriteFile,
		Title:       "Write file",
		Icon:        "pen-line",
		Group:       groupWorkspace,
		Description: "Create or overwrite a file in the agent workspace - reports, code, data, notes. The user can open, share and save workspace files.",
		Schema:      object(map[string]any{"path": str("Path relative to the workspace, e.g. report.md or src/main.py."), "content": str("The full file content.")}, "path", "content"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			_ = json.Unmarshal(raw, &a)
			if err := writeWorkspaceFile(env, a.Path, []byte(a.Content)); err != nil {
				return Errorf("can't write %s: %v", a.Path, err)
			}
			return Result{Text: fmt.Sprintf("Wrote %s (%s).", a.Path, HumanBytes(int64(len(a.Content)))), Files: []string{a.Path}}
		},
	}
}
