// Package appupdate checks the Pocket Agent APK releases on GitHub.
package appupdate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
)

const (
	repository = "xmhrnx/pocket-agent"
	apkName    = "pocket-agent.apk"
)

// Release is a published APK newer than the installed version.
type Release struct {
	Version     string
	DownloadURL string
}

// Check looks for an APK in the latest stable GitHub release. A nil release
// with no error means the installed version is current.
func Check(ctx context.Context, installedVersion, installedBuild string) (*Release, error) {
	current, err := installedVersionParts(installedVersion, installedBuild)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repository+"/releases/latest", nil)
	if err != nil {
		return nil, fmt.Errorf("create GitHub release request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch GitHub release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch GitHub release: %s", resp.Status)
	}
	return readRelease(io.LimitReader(resp.Body, 1<<20), current)
}

func readRelease(body io.Reader, current [4]uint64) (*Release, error) {
	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(body).Decode(&release); err != nil {
		return nil, fmt.Errorf("decode GitHub release: %w", err)
	}
	if release.Draft || release.Prerelease {
		return nil, nil
	}
	version := strings.TrimPrefix(release.Tag, "v")
	latest, err := versionParts(version)
	if err != nil {
		return nil, fmt.Errorf("read GitHub release version: %w", err)
	}
	if slices.Compare(latest[:], current[:]) <= 0 {
		return nil, nil
	}
	for _, asset := range release.Assets {
		if asset.Name == apkName && asset.State == "uploaded" {
			return &Release{
				Version:     version,
				DownloadURL: "https://github.com/" + repository + "/releases/download/" + release.Tag + "/" + apkName,
			}, nil
		}
	}
	return nil, errors.New("the latest GitHub release has no APK yet")
}
