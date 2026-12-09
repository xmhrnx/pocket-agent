package app

import (
	"context"
	"github.com/mehran9675/pocket-agent/internal/ui/media"
	"image"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2/system/open"

	"github.com/xmhrnx/giode/v2"
)

// openLink opens url in the browser, or copies it when it can't.
func (a *App) openLink(u string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := open.URL(ctx, a.win, u); err != nil {
			a.Post(func() { a.copyText(u) })
		}
	}()
}

// loadMarkdownImage loads an image a reply shows: from the web, a data:
// URI, or a file in the workspace - never elsewhere on the device.
func loadMarkdownImage(src, dir string) (image.Image, error) {
	switch {
	case strings.HasPrefix(src, "http://"), strings.HasPrefix(src, "https://"), strings.HasPrefix(src, "data:"):
	default:
		p, err := media.ResolvePath(src, dir)
		if err != nil {
			return nil, err
		}
		src = p
	}
	img, err := giode.MarkdownFetchImage(src)
	if err != nil {
		return nil, err
	}
	return media.Resize(img, media.MaxImageSide), nil
}
