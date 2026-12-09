package widgets

import (
	"github.com/xmhrnx/giode/v2"
)

// Spacer takes up the free space in a row or column.
func Spacer() El { return giode.Box(St{FlexGrow: 1}) }
