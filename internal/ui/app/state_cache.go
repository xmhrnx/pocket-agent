package app

import (
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
)

var scrollContent = map[*scroll.Scroll]*struct{ fn func() widgets.El }{}

func (a *App) dropInput(key string) { delete(a.inputs, key) }

// scrollBar styles scroll bars: thin on desktops, hidden on phones and
// tablets, where swiping needs no bar.
func scrollBar() giode.ScrollBar {
	return giode.ScrollBar{Width: 4, ThumbColor: "theme.border", Radius: 2, Hidden: isMobile()}
}
