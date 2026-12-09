package widgets

import (
	"github.com/xmhrnx/giode/v2"
)

// Col stacks kids top to bottom.
func Col(st St, kids ...El) El { return giode.Stack(st, kids...) }
