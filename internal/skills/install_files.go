package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// installFiles writes a skill from its files, replacing any installed
// skill of the same name. Paths are slash-separated and must stay
// inside the skill's folder.
func (l *Library) installFiles(files map[string][]byte) (*Skill, error) {
	name, err := checkSource(string(files["SKILL.md"]))
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(l.dir, name)
	tmp := dir + ".installing"
	_ = os.RemoveAll(tmp)
	if err := writeFiles(tmp, files); err != nil {
		_ = os.RemoveAll(tmp)
		return nil, err
	}
	_ = os.RemoveAll(dir)
	if err := os.Rename(tmp, dir); err != nil {
		return nil, err
	}
	l.changed()
	return l.Get(name)
}

// writeFiles writes files under dir, refusing paths that leave it
// (backslashes and drive letters included, on Windows).
func writeFiles(dir string, files map[string][]byte) error {
	for rel, b := range files {
		local := filepath.FromSlash(rel)
		if !filepath.IsLocal(local) {
			return fmt.Errorf("the skill has a file outside its folder: %s", rel)
		}
		p := filepath.Join(dir, local)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func depth(dir string) int {
	if dir == "." {
		return 0
	}
	return strings.Count(dir, "/") + 1
}
