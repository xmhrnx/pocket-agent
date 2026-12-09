package skills

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Slug turns a display name into a skill name.
func Slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	dash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.TrimRight(b.String(), "-")
	if len(out) > 64 {
		out = strings.TrimRight(out[:64], "-")
	}
	return out
}

// List returns the installed skills sorted by name. Folders without a
// readable SKILL.md are skipped.
func (l *Library) List() []*Skill {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cache != nil {
		return l.cache
	}
	ents, _ := os.ReadDir(l.dir)
	var out []*Skill
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if s, err := l.read(e.Name()); err == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	if out == nil {
		out = []*Skill{}
	}
	l.cache = out
	return out
}

func (l *Library) changed() {
	l.mu.Lock()
	l.cache = nil
	l.mu.Unlock()
}

// Get returns the skill named name.
func (l *Library) Get(name string) (*Skill, error) {
	for _, s := range l.List() {
		if s.Name == name {
			return s, nil
		}
	}
	return nil, fmt.Errorf("no skill named %q", name)
}

func (l *Library) read(name string) (*Skill, error) {
	if !nameRE.MatchString(name) {
		return nil, fmt.Errorf("no skill named %q", name)
	}
	dir := filepath.Join(l.dir, name)
	b, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return nil, fmt.Errorf("no skill named %q", name)
	}
	meta, body := parse(string(b))
	s := &Skill{Name: name, Description: meta["description"], Body: body}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil //nolint:nilerr // unreadable entries are left out of the listing
		}
		rel, _ := filepath.Rel(dir, p)
		if rel = filepath.ToSlash(rel); rel != "SKILL.md" {
			s.Files = append(s.Files, rel)
		}
		return nil
	})
	return s, nil
}

// Source returns the skill's SKILL.md as written.
func (l *Library) Source(name string) (string, error) {
	if !nameRE.MatchString(name) {
		return "", fmt.Errorf("no skill named %q", name)
	}
	b, err := os.ReadFile(filepath.Join(l.dir, name, "SKILL.md"))
	return string(b), err
}

// ReadFile returns one of a skill's files.
func (l *Library) ReadFile(name, rel string) (string, error) {
	if !nameRE.MatchString(name) {
		return "", fmt.Errorf("no skill named %q", name)
	}
	clean := path.Clean("/" + strings.ReplaceAll(rel, "\\", "/"))[1:]
	if clean == "" {
		return "", errors.New("give a file path")
	}
	if !filepath.IsLocal(filepath.FromSlash(clean)) {
		return "", fmt.Errorf("skill %s has no file %s", name, clean)
	}
	b, err := os.ReadFile(filepath.Join(l.dir, name, filepath.FromSlash(clean)))
	if err != nil {
		return "", fmt.Errorf("skill %s has no file %s", name, clean)
	}
	return string(b), nil
}
