package media

import (
	"errors"
	"path"
	"path/filepath"
	"strings"
)

// ResolvePath resolves src inside dir, refusing paths that leave it.
func ResolvePath(src, dir string) (string, error) {
	if dir == "" {
		return "", errors.New("no workspace")
	}
	rel := path.Clean("/" + strings.TrimPrefix(src, "file://"))[1:]
	if rel == "" {
		return "", errors.New("no file")
	}
	return filepath.Join(dir, filepath.FromSlash(rel)), nil
}

// IsWebURL reports whether src is an http(s) address.
func IsWebURL(src string) bool {
	return strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://")
}
