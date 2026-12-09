package skills

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"
)

// InstallURL downloads and installs a skill: a link to a zip or to a
// SKILL.md. GitHub page links are turned into their raw files.
func (l *Library) InstallURL(ctx context.Context, raw string) (*Skill, error) {
	raw = strings.TrimSpace(raw)
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	// A GitHub folder comes with all its files when the API allows.
	if owner, repo, ref, dir, ok := githubTree(raw); ok {
		files := map[string][]byte{}
		if err := fetchTree(ctx, owner, repo, ref, dir, "", files, new(int)); err == nil && files["SKILL.md"] != nil {
			return l.installFiles(files)
		}
	}
	u := rawURL(raw)
	data, err := download(ctx, u, maxTotal)
	if err != nil {
		return nil, err
	}
	return l.Install(path.Base(u), data)
}

func download(ctx context.Context, u string, limit int) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("%s is larger than %d MB", path.Base(u), limit>>20)
	}
	return data, nil
}
