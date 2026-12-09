package widgets

import (
	"github.com/xmhrnx/giode/v2"
)

// Row lays kids out side by side, vertically centered and unwrapped
// unless st says otherwise.
func Row(st St, kids ...El) El {
	if st.Align == "" {
		st.Align = giode.AlignCenter
	}
	if st.Wrap == "" {
		st.Wrap = giode.WrapNoWrap
	}
	return giode.Row(st, kids...)
}
