package skills

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
)

// githubTree splits a github.com folder link.
func githubTree(u string) (owner, repo, ref, dir string, ok bool) {
	const gh = "https://github.com/"
	if !strings.HasPrefix(u, gh) {
		return
	}
	parts := strings.SplitN(strings.TrimSuffix(strings.TrimPrefix(u, gh), "/"), "/", 5)
	if len(parts) < 4 || parts[2] != "tree" || strings.HasSuffix(u, ".md") {
		return
	}
	if len(parts) == 5 {
		dir = parts[4]
	}
	return parts[0], parts[1], parts[3], dir, true
}

// fetchTree downloads a repository folder through GitHub's contents
// API into files, keyed by path relative to the folder.
func fetchTree(ctx context.Context, owner, repo, ref, dir, rel string, files map[string][]byte, total *int) error {
	api := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, path.Join(dir, rel), ref)
	b, err := download(ctx, api, maxFile)
	if err != nil {
		return err
	}
	var ents []struct {
		Name        string `json:"name"`
		Type        string `json:"type"`
		Size        int    `json:"size"`
		DownloadURL string `json:"download_url"`
	}
	if err := json.Unmarshal(b, &ents); err != nil {
		return err
	}
	for _, e := range ents {
		p := path.Join(rel, e.Name)
		switch e.Type {
		case "dir":
			if err := fetchTree(ctx, owner, repo, ref, dir, p, files, total); err != nil {
				return err
			}
		case "file":
			if *total += e.Size; *total > maxTotal {
				return errors.New("the skill is larger than 8 MB")
			}
			data, err := download(ctx, e.DownloadURL, maxFile)
			if err != nil {
				return err
			}
			files[p] = data
		}
	}
	return nil
}

// rawURL maps github.com links to files and folders onto downloadable
// ones: a blob to its raw file, a tree to the SKILL.md inside it (the
// fallback when the folder can't be listed).
func rawURL(u string) string {
	const gh = "https://github.com/"
	if !strings.HasPrefix(u, gh) {
		return u
	}
	parts := strings.SplitN(strings.TrimPrefix(u, gh), "/", 5)
	if len(parts) < 5 || (parts[2] != "blob" && parts[2] != "tree") {
		return u
	}
	p := parts[4]
	if parts[2] == "tree" && !strings.HasSuffix(p, "SKILL.md") {
		p = strings.TrimSuffix(p, "/") + "/SKILL.md"
	}
	return "https://raw.githubusercontent.com/" + parts[0] + "/" + parts[1] + "/" + parts[3] + "/" + p
}
