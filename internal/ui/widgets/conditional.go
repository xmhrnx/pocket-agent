package widgets

import (
	"github.com/xmhrnx/giode/v2"
)

// When returns el, or an empty box when cond is false.
func When(cond bool, el func() El) El {
	if !cond {
		return giode.Box(St{Display: giode.DisplayNone})
	}
	return el()
}
