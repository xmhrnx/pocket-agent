package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func listFilesTool() *Tool {
	return &Tool{
		Name:        ToolListFiles,
		Title:       "List files",
		Icon:        "folder",
		Group:       groupWorkspace,
		Description: "List the files in the agent workspace (recursively), with sizes.",
		Schema:      object(map[string]any{"path": str("Optional sub-directory, default the workspace root.")}),
		Run: func(_ context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Path string `json:"path"`
			}
			_ = json.Unmarshal(raw, &a)
			var lines []string
			err := inWorkspace(env, a.Path, func(root *os.Root, rel string) error {
				dir := filepath.ToSlash(rel)
				return fs.WalkDir(root.FS(), dir, func(p string, d fs.DirEntry, err error) error {
					if err != nil || p == dir {
						return nil //nolint:nilerr // unreadable entries are left out of the listing
					}
					if d.IsDir() {
						lines = append(lines, p+"/")
						return nil
					}
					var size int64
					if info, err := d.Info(); err == nil {
						size = info.Size()
					}
					lines = append(lines, fmt.Sprintf("%s (%s)", p, HumanBytes(size)))
					return nil
				})
			})
			if err != nil {
				return Errorf("%v", err)
			}
			if len(lines) == 0 {
				return Result{Text: "The workspace is empty."}
			}
			sort.Strings(lines)
			return Result{Text: strings.Join(lines, "\n")}
		},
	}
}
