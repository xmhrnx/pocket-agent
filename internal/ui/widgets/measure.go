package widgets

import "gioui.org/layout"

type measure struct {
	el     El
	height func(dp float32)
}

func (m measure) Layout(gtx layout.Context) layout.Dimensions {
	dims := m.el.Layout(gtx)
	m.height(float32(dims.Size.Y) / gtx.Metric.PxPerDp)
	return dims
}
