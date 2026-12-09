package app

import (
	"strings"
)

func ifStr(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}

func titleFromText(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 48 {
		s = string(r[:48]) + "…"
	}
	if s == "" {
		s = tr("New chat")
	}
	return s
}
