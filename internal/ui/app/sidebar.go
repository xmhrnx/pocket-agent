package app

import (
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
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
	s.search = giode.Input.Text(tr("Search"), widgets.St{
		Background: "theme.surface", BorderColor: "transparent", BorderRadius: 10,
		Padding: giode.Inset{Left: 36, Right: 10, Top: 9, Bottom: 9}, Color: "theme.text", FontSize: theme.SizeCallout,
	}).Label(tr("Search conversations"))
	return s
}
