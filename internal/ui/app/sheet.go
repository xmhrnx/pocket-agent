package app

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/sheet"

	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
)

// sheetSpec describes the open sheet: a bottom sheet on phones, a
// centered dialog on wider screens (Giode's Sheet, Adaptive).
type sheetSpec struct {
	key    string
	title  string
	body   func() widgets.El
	footer func() widgets.El // pinned below the scrolling body
}

// openSheet shows a sheet; it returns the spec so a footer can be set.
func (a *App) openSheet(key, title string, body func() widgets.El) *sheetSpec {
	a.sheet = &sheetSpec{key: key, title: title, body: body}
	a.sheetOpen = true
	return a.sheet
}

func (a *App) closeSheet() { a.sheetOpen = false }

// newSheet is for sheets with their own open state.
func newSheet(open *bool, content func() widgets.El) *sheet.Sheet {
	return giode.Sheet(open, content).Adaptive(true)
}
