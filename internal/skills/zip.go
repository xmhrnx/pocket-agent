package skills

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
)

func (l *Library) installZip(data []byte) (*Skill, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("can't read the zip: %w", err)
	}
	// The shallowest SKILL.md marks the skill's root.
	root := ""
	found := false
	for _, f := range zr.File {
		p := path.Clean(f.Name)
		if path.Base(p) != "SKILL.md" || strings.HasPrefix(p, "__MACOSX/") {
			continue
		}
		if dir := path.Dir(p); !found || depth(dir) < depth(root) {
			root, found = dir, true
		}
	}
	if !found {
		return nil, errors.New("the zip has no SKILL.md")
	}
	files := map[string][]byte{}
	total := 0
	for _, f := range zr.File {
		p := path.Clean(f.Name)
		if f.FileInfo().IsDir() || strings.HasPrefix(p, "__MACOSX/") || strings.HasPrefix(p, "../") || path.IsAbs(p) {
			continue
		}
		rel := p
		if root != "." {
			if !strings.HasPrefix(p, root+"/") {
				continue
			}
			rel = strings.TrimPrefix(p, root+"/")
		}
		if f.UncompressedSize64 > maxFile {
			return nil, fmt.Errorf("%s is larger than 1 MB", rel)
		}
		b, err := readZipEntry(f)
		if err != nil {
			return nil, err
		}
		if len(b) > maxFile {
			return nil, fmt.Errorf("%s is larger than 1 MB", rel)
		}
		if total += len(b); total > maxTotal {
			return nil, errors.New("the skill is larger than 8 MB")
		}
		files[rel] = b
	}
	return l.installFiles(files)
}

// readZipEntry reads at most maxFile+1 bytes of f; the size in the
// header isn't trusted.
func readZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return io.ReadAll(io.LimitReader(rc, maxFile+1))
}
