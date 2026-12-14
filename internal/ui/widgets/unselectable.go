package widgets

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
)

type unselectable struct{ el El }

func (u unselectable) Layout(gtx layout.Context) layout.Dimensions {
	return kit.Unselectable(u.el.Layout)(gtx)
}
