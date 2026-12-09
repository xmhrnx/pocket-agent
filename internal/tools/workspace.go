package tools

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var errNoWorkspace = errors.New("no workspace - file tools work in agent mode")

// workspaceRel turns p into a path relative to the workspace, "." for
// the workspace itself; leading slashes and ".." can't climb above it.
func workspaceRel(env *Env, p string) (string, error) {
	if env == nil || env.Workspace == "" {
		return "", errNoWorkspace
	}
	sep := string(filepath.Separator)
	rel := strings.TrimLeft(filepath.Clean(sep+filepath.FromSlash(strings.TrimSpace(p))), sep)
	if rel == "" {
		return ".", nil
	}
	return rel, nil
}

// inWorkspace calls fn with the workspace opened as an os.Root, which
// also keeps symlinks from leading outside it, and p relative to it.
func inWorkspace(env *Env, p string, fn func(root *os.Root, rel string) error) error {
	rel, err := workspaceRel(env, p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(env.Workspace, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(env.Workspace)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return fn(root, rel)
}

func readWorkspaceFile(env *Env, p string) ([]byte, error) {
	var b []byte
	err := inWorkspace(env, p, func(root *os.Root, rel string) error {
		var err error
		b, err = root.ReadFile(rel)
		return err
	})
	return b, err
}

// writeWorkspaceFile writes data to p, creating its directories.
func writeWorkspaceFile(env *Env, p string, data []byte) error {
	return inWorkspace(env, p, func(root *os.Root, rel string) error {
		if err := root.MkdirAll(filepath.Dir(rel), 0o700); err != nil {
			return err
		}
		return root.WriteFile(rel, data, 0o600)
	})
}
