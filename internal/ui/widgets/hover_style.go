package widgets

import (
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/xmhrnx/giode/v2"
)

// HoverBg is the background for a pressable in state s: the hover or
// pressed tint, else base.
func HoverBg(s giode.PressState, base string) string {
	switch {
	case s.Pressed:
		return theme.T.Pressed
	case s.Hovered:
		return theme.T.Hover
	}
	return base
}
