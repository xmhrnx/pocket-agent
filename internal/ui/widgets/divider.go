package widgets

import (
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/xmhrnx/giode/v2"
)

// HDivider is a full-width hairline between stacked content.
func HDivider() El { return giode.Box(St{Height: 1, Width: -1, Background: theme.T.Border}) }

// VDivider is a full-height hairline between side-by-side panes.
func VDivider() El { return giode.Box(St{Width: 1, Height: -1, Background: theme.T.Border}) }
