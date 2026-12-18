package appupdate

import (
	"strings"
	"testing"
)

func TestReadRelease(t *testing.T) {
	const apk = `,"assets":[{"name":"pocket-agent.apk","state":"uploaded"}]`
	current, err := installedVersionParts("1.9.2", "30")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, tag, fields, want string
		wantErr                 bool
	}{
		{name: "newer version", tag: "v1.10.0", fields: apk, want: "1.10.0"},
		{name: "older version", tag: "v1.9.1.40", fields: apk},
		{name: "current version", tag: "v1.9.2", fields: apk},
		{name: "newer build", tag: "v1.9.2.31", fields: apk, want: "1.9.2.31"},
		{name: "current build", tag: "v1.9.2.30", fields: apk},
		{name: "older build", tag: "v1.9.2.29", fields: apk},
		{name: "prerelease", tag: "v2.0.0", fields: `,"prerelease":true` + apk},
		{name: "draft", tag: "v2.0.0", fields: `,"draft":true` + apk},
		{name: "no APK", tag: "v2.0.0", fields: `,"assets":[{"name":"pocket-agent.aab","state":"uploaded"}]`, wantErr: true},
		{name: "pending APK", tag: "v2.0.0", fields: `,"assets":[{"name":"pocket-agent.apk","state":"open"}]`, wantErr: true},
		{name: "invalid tag", tag: "latest", fields: apk, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReader(`{"tag_name":"` + tc.tag + `"` + tc.fields + `}`)
			release, err := readRelease(body, current)
			if tc.wantErr {
				if err == nil || release != nil {
					t.Fatalf("got %v, %v, want an error without a release", release, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if release != nil {
					t.Fatalf("got %+v, want no update", release)
				}
				return
			}
			wantURL := "https://github.com/xmhrnx/pocket-agent/releases/download/" + tc.tag + "/pocket-agent.apk"
			if release == nil || release.Version != tc.want || release.DownloadURL != wantURL {
				t.Fatalf("got %+v, want version %s and URL %s", release, tc.want, wantURL)
			}
		})
	}
}
