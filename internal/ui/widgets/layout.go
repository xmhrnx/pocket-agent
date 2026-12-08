package widgets

import (
	"github.com/xmhrnx/giode/v2"
	pr "github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Spacer takes up the free space in a row or column.
func Spacer() El { return giode.Box(St{FlexGrow: 1}) }

// Gap is empty space w wide and h high.
func Gap(w, h int) El { return giode.Box(St{Width: pr.Width(w), Height: pr.Height(h)}) }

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

// Col stacks kids top to bottom.
func Col(st St, kids ...El) El { return giode.Stack(st, kids...) }

// When returns el, or an empty box when cond is false.
func When(cond bool, el func() El) El {
	if !cond {
		return giode.Box(St{Display: giode.DisplayNone})
	}
	return el()
}
