package skills

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Delete removes a skill.
func (l *Library) Delete(name string) error {
	if !nameRE.MatchString(name) {
		return fmt.Errorf("no skill named %q", name)
	}
	defer l.changed()
	return os.RemoveAll(filepath.Join(l.dir, name))
}

// Save writes source as the SKILL.md of the skill it names, creating
// the skill or replacing its SKILL.md; prev, when set and different,
// is the skill's old name, whose folder is renamed.
func (l *Library) Save(prev, source string) (*Skill, error) {
	name, err := checkSource(source)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(l.dir, name)
	if prev != "" && prev != name {
		if _, err := os.Stat(dir); err == nil {
			return nil, fmt.Errorf("a skill named %s already exists", name)
		}
		if nameRE.MatchString(prev) {
			if err := os.Rename(filepath.Join(l.dir, prev), dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(source), 0o600); err != nil {
		return nil, err
	}
	l.changed()
	return l.Get(name)
}

// Create writes a new skill from its parts.
func (l *Library) Create(name, description, body string) (*Skill, error) {
	name = Slug(name)
	if name == "" {
		return nil, errors.New("give the skill a name")
	}
	if _, err := os.Stat(filepath.Join(l.dir, name)); err == nil {
		return nil, fmt.Errorf("a skill named %s already exists", name)
	}
	return l.Save("", Compose(name, description, body))
}

// Compose builds a SKILL.md.
func Compose(name, description, body string) string {
	description = strings.Join(strings.Fields(description), " ")
	return fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n", name, yamlString(description), strings.TrimSpace(body))
}
