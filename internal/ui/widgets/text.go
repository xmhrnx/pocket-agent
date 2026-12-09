package widgets

import (
	"gioui.org/unit"
	pr "github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// TextStyle is a text style shorthand.
func TextStyle(size float32, color string, weight ...pr.FontWeight) St {
	st := St{FontSize: unit.Sp(size), Color: color}
	if len(weight) > 0 {
		st.FontWeight = weight[0]
	}
	return st
}
