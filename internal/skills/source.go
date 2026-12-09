package skills

import (
	"errors"
	"strings"
)

// checkSource validates a SKILL.md and returns its skill name.
func checkSource(src string) (string, error) {
	meta, body := parse(src)
	name := Slug(meta["name"])
	if name == "" || !nameRE.MatchString(name) {
		return "", errors.New("SKILL.md needs a name in its frontmatter")
	}
	if strings.TrimSpace(meta["description"]) == "" {
		return "", errors.New("SKILL.md needs a description saying when to use the skill")
	}
	if strings.TrimSpace(body) == "" {
		return "", errors.New("SKILL.md has no instructions after its frontmatter")
	}
	return name, nil
}

// parse splits SKILL.md into its frontmatter's top-level string fields
// and its body. Only the simple YAML skills use is understood: key:
// value lines, quoted values, and folded or literal blocks.
func parse(src string) (map[string]string, string) {
	meta := map[string]string{}
	src = strings.TrimPrefix(strings.ReplaceAll(src, "\r\n", "\n"), "\ufeff")
	if !strings.HasPrefix(src, "---\n") {
		return meta, src
	}
	end := strings.Index(src[4:], "\n---")
	if end < 0 {
		return meta, src
	}
	head := src[4 : 4+end]
	body := strings.TrimLeft(src[4+end+4:], "-")
	body = strings.TrimPrefix(body, "\n")
	lines := strings.Split(head, "\n")
	for i := 0; i < len(lines); i++ {
		ln := lines[i]
		if ln == "" || ln[0] == ' ' || ln[0] == '\t' || ln[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(ln, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if v == ">" || v == "|" || v == ">-" || v == "|-" {
			var block []string
			for i+1 < len(lines) && (lines[i+1] == "" || lines[i+1][0] == ' ' || lines[i+1][0] == '\t') {
				i++
				block = append(block, strings.TrimSpace(lines[i]))
			}
			sep := " "
			if v[0] == '|' {
				sep = "\n"
			}
			v = strings.TrimSpace(strings.Join(block, sep))
		} else if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
			if ln[len(ln)-1] == '"' {
				v = strings.ReplaceAll(strings.ReplaceAll(v, `\"`, `"`), `\\`, `\`)
			} else {
				v = strings.ReplaceAll(v, "''", "'")
			}
		}
		meta[strings.TrimSpace(k)] = v
	}
	return meta, body
}

// yamlString quotes s when plain YAML would misread it.
func yamlString(s string) string {
	if s == "" || strings.ContainsAny(s, ":#'\"{}[]&*!|>%@`") || strings.HasPrefix(s, "-") {
		return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
	}
	return s
}
