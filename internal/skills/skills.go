// Package skills stores installed skills: folders holding a SKILL.md -
// a name and description in YAML frontmatter, then instructions - and
// any files those instructions refer to. Models see each skill's name
// and description and load the rest on demand.
package skills

import (
	"os"
	"regexp"
	"sync"
)

// Skill is an installed skill.
type Skill struct {
	// Name identifies the skill and names its folder.
	Name        string
	Description string
	// Body is SKILL.md after the frontmatter.
	Body string
	// Files are the skill's other files, slash-separated and relative.
	Files []string
}

// Library is the folder skills are installed in. It caches the list,
// which changes only through its methods.
type Library struct {
	dir   string
	mu    sync.Mutex
	cache []*Skill
}

// Open opens (creating) the library at dir.
func Open(dir string) *Library {
	_ = os.MkdirAll(dir, 0o700)
	return &Library{dir: dir}
}

const (
	maxFile  = 1 << 20 // per file
	maxTotal = 8 << 20 // per skill
)

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
