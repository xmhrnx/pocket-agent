package local

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// HFModel is a Hugging Face search hit.
type HFModel struct {
	ID        string `json:"id"`
	Downloads int    `json:"downloads"`
	Likes     int    `json:"likes"`
}

// HFFile is a GGUF file in a repo.
type HFFile struct {
	Path string
	Size int64
}

// SearchHF finds GGUF repos on Hugging Face.
func SearchHF(ctx context.Context, query string) ([]HFModel, error) {
	u := "https://huggingface.co/api/models?filter=gguf&sort=downloads&direction=-1&limit=25&search=" + url.QueryEscape(query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := dlClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Hugging Face search failed: HTTP %d", resp.StatusCode) //nolint:staticcheck // ST1005: starts with a name
	}
	var out []HFModel
	return out, json.NewDecoder(resp.Body).Decode(&out)
}

// RepoFiles lists the GGUF files of a repo, smallest first.
func RepoFiles(ctx context.Context, repo string) ([]HFFile, error) {
	u := "https://huggingface.co/api/models/" + repo + "/tree/main?recursive=true"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := dlClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("couldn't list %s: HTTP %d", repo, resp.StatusCode)
	}
	var tree []struct {
		Type string `json:"type"`
		Path string `json:"path"`
		Size int64  `json:"size"`
		LFS  *struct {
			Size int64 `json:"size"`
		} `json:"lfs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tree); err != nil {
		return nil, err
	}
	var files []HFFile
	for _, t := range tree {
		low := strings.ToLower(t.Path)
		if t.Type != "file" || !strings.HasSuffix(low, ".gguf") || strings.Contains(low, "mmproj") {
			continue
		}
		// Split models (-00001-of-00003) aren't supported.
		if strings.Contains(low, "-of-0") {
			continue
		}
		size := t.Size
		if t.LFS != nil {
			size = t.LFS.Size
		}
		files = append(files, HFFile{Path: t.Path, Size: size})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Size < files[j].Size })
	return files, nil
}
