package tools

import (
	"context"
	"encoding/json"
	"strings"
)

func editFileTool() *Tool {
	return &Tool{
		Name:        ToolEditFile,
		Title:       "Edit file",
		Icon:        "pencil",
		Group:       groupWorkspace,
		Description: "Replace an exact snippet in a workspace file. old_text must occur exactly once.",
		Schema: object(map[string]any{
			"path":     str("Path relative to the workspace."),
			"old_text": str("The exact text to replace."),
			"new_text": str("The replacement."),
		}, "path", "old_text", "new_text"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Path    string `json:"path"`
				OldText string `json:"old_text"`
				NewText string `json:"new_text"`
			}
			_ = json.Unmarshal(raw, &a)
			b, err := readWorkspaceFile(env, a.Path)
			if err != nil {
				return Errorf("can't read %s: %v", a.Path, err)
			}
			s := string(b)
			switch n := strings.Count(s, a.OldText); {
			case a.OldText == "" || n == 0:
				return Errorf("old_text not found in %s", a.Path)
			case n > 1:
				return Errorf("old_text occurs %d times in %s; include more context", n, a.Path)
			}
			s = strings.Replace(s, a.OldText, a.NewText, 1)
			if err := writeWorkspaceFile(env, a.Path, []byte(s)); err != nil {
				return Errorf("can't write %s: %v", a.Path, err)
			}
			return Result{Text: "Edited " + a.Path + ".", Files: []string{a.Path}}
		},
	}
}
