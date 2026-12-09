package tools

import (
	"context"
	"encoding/json"
	"os"
)

func deleteFileTool() *Tool {
	return &Tool{
		Name:        ToolDeleteFile,
		Title:       "Delete file",
		Icon:        "trash-2",
		Group:       groupWorkspace,
		Approval:    true,
		Description: "Delete a file or directory from the agent workspace.",
		Schema:      object(map[string]any{"path": str("Path relative to the workspace.")}, "path"),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Path string `json:"path"`
			}
			_ = json.Unmarshal(raw, &a)
			if rel, err := workspaceRel(env, a.Path); err != nil || rel == "." {
				return Errorf("refusing to delete %q", a.Path)
			}
			err := inWorkspace(env, a.Path, func(root *os.Root, rel string) error {
				return root.RemoveAll(rel)
			})
			if err != nil {
				return Errorf("%v", err)
			}
			return Result{Text: "Deleted " + a.Path + ".", Files: []string{a.Path}}
		},
	}
}
