package app

import (
	"context"
	"errors"

	"github.com/mehran9675/pocket-agent/internal/ui/media"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"
)

// openMedia plays video or audio in another app: a link opens in the
// system's handler for it, a workspace file in the app the system picks
// for its type.
func (a *App) openMedia(src, dir string) {
	if media.IsWebURL(src) {
		a.openLink(src)
		return
	}
	p, err := media.ResolvePath(src, dir)
	if err != nil {
		a.toast(giode.ToastError, tr("This file no longer exists."))
		return
	}
	a.openFile(p)
}

// openFile opens a file in the app the system picks for its type.
func (a *App) openFile(path string) {
	go func() {
		if err := open.With(context.Background(), a.win, path); err != nil && !errors.Is(err, giode.ErrCanceled) {
			a.toast(giode.ToastError, tr("Couldn't open it: {error}", "error", err))
		}
	}()
}

// openViewer shows an image full screen, zoomable.
func (a *App) openViewer(src, dir, alt string) {
	a.viewer = viewerState{src: src, dir: dir, alt: alt}
	a.viewerZoom = nil
	a.navigate("viewer")
}

// viewerState is the image the viewer shows.
type viewerState struct{ src, dir, alt string }
