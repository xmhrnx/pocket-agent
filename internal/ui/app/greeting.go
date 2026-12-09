package app

import (
	"time"
)

func greeting() string {
	h := time.Now().Hour()
	switch {
	case h < 5:
		return tr("Working late?")
	case h < 12:
		return tr("Good morning")
	case h < 18:
		return tr("Good afternoon")
	}
	return tr("Good evening")
}
