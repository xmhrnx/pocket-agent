package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mehran9675/pocket-agent/internal/tools"
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
)

// fileViewer shows a workspace file: Markdown rendered, other text as
// code.
func (a *App) fileViewer(spec string, compact bool) widgets.El {
	// Workspace files only: the route names a path inside one.
	convID, rel, ok := strings.Cut(spec, "/")
	if !ok || !filepath.IsLocal(convID) || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return a.pageScaffold("file", tr("File"), compact, nil, func() widgets.El { return widgets.Text(tr("Not found"), theme.SizeBody, theme.T.Muted) })
	}
	full := filepath.Join(a.st.Workspace(convID), filepath.FromSlash(rel))
	actions := widgets.Row(widgets.St{Gap: 2},
		widgets.IconButton("fv/copy", "copy", tr("Copy"), 18, theme.T.Text2, func() {
			if b, err := os.ReadFile(full); err == nil {
				a.copyText(string(b))
			}
		}),
		widgets.IconButton("fv/open", "external-link", tr("Open in another app"), 18, theme.T.Text2, func() { a.openFile(full) }),
		widgets.IconButton("fv/share", "share", tr("Share"), 18, theme.T.Text2, func() { a.shareFile(full, mimeOf(rel)) }),
	)
	return a.pageScaffold("file/"+spec, lastPathElem(rel), compact, actions, func() widgets.El {
		switch kind := mediaKind(rel); kind {
		case mediaImage:
			return a.chatImage("fv/img/"+spec, rel, "", a.st.Workspace(convID))
		case mediaVideo, mediaAudio:
			return a.mediaCard("fv/media/"+spec, kind, rel, "", a.st.Workspace(convID))
		}
		v, err := a.readViewed(full)
		if err != nil {
			return widgets.Text(tr("This file no longer exists."), theme.SizeBody, theme.T.Muted)
		}
		info := fmt.Sprintf(tr("%s · %s"), rel, tools.HumanBytes(v.size))
		var body widgets.El
		if strings.HasSuffix(strings.ToLower(rel), ".md") {
			dir := filepath.Dir(full)
			body = giode.SelectionArea("file/"+spec, a.markdownDoc("file/"+spec, v.text, dir))
		} else {
			body = giode.Box(widgets.St{Width: -1, Padding: giode.UniformInset(14), BorderRadius: 12, Background: theme.T.CodeBg, BorderWidth: 1, BorderColor: theme.T.CodeBorder},
				widgets.CodeText("file/"+spec, v.text, 13, theme.T.Text))
		}
		return widgets.Col(widgets.St{Gap: 14, Width: -1}, widgets.Text(info, theme.SizeCaption, theme.T.Muted), body)
	})
}

// viewedFile is the file the file viewer shows, kept between frames
// while its size and modification time stay the same. text is cut
// short for very large files.
type viewedFile struct {
	path string
	size int64
	mod  time.Time
	text string
	err  error
}

// readViewed reads path for the file viewer, from disk only when it has
// changed since the last frame.
func (a *App) readViewed(path string) (*viewedFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	v := &a.viewed
	if v.path != path || v.size != info.Size() || !v.mod.Equal(info.ModTime()) {
		b, err := os.ReadFile(path)
		text := string(b)
		if len(text) > 400_000 {
			text = text[:400_000] + tr("\n\n… (truncated)")
		}
		*v = viewedFile{path: path, size: info.Size(), mod: info.ModTime(), text: text, err: err}
	}
	return v, v.err
}
