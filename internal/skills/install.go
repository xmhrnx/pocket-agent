package skills

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Install adds a skill from a file's bytes: a zip holding a SKILL.md
// (at its root or in one folder), or a SKILL.md itself. An installed
// skill of the same name is replaced.
func (l *Library) Install(filename string, data []byte) (*Skill, error) {
	if bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return l.installZip(data)
	}
	if !strings.HasPrefix(strings.TrimSpace(string(data)), "---") {
		return nil, fmt.Errorf("%s is not a skill: expected a .zip or a SKILL.md with name and description", filename)
	}
	name, err := checkSource(string(data))
	if err != nil {
		return nil, err
	}
	_ = os.RemoveAll(filepath.Join(l.dir, name))
	return l.Save("", string(data))
}
