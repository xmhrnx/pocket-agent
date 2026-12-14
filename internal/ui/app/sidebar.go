package app

import (
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2/ui/components/input"
)

type sidebarView struct {
	a      *App
	search *input.Input
	// current holds each conversation row built this frame, for the
	// swipeable wrapping it.
	current map[string]widgets.El
}

func newSidebar(a *App) *sidebarView {
	s := &sidebarView{a: a}
	s.search = sidebarSearch()
	return s
}
