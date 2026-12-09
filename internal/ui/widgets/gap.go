package widgets

import (
	"github.com/xmhrnx/giode/v2"
	pr "github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Gap is empty space w wide and h high.
func Gap(w, h int) El { return giode.Box(St{Width: pr.Width(w), Height: pr.Height(h)}) }
