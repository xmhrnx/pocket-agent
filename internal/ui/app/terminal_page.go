package app

import (
	"strconv"
)

func portSuffix(p int) string {
	if p == 0 || p == 22 {
		return ""
	}
	return ":" + strconv.Itoa(p)
}

// hostUseKey is the editor's key toggle, kept across frames.
func (a *App) hostUseKey(k string, init bool) *bool {
	if a.hostKeys == nil {
		a.hostKeys = map[string]*bool{}
	}
	if v, ok := a.hostKeys[k]; ok {
		return v
	}
	v := init
	a.hostKeys[k] = &v
	return &v
}

func portText(p int) string {
	if p == 0 {
		return ""
	}
	return strconv.Itoa(p)
}
