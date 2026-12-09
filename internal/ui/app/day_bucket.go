package app

import (
	"time"
)

func dayBucket(t time.Time) string {
	now := time.Now()
	y1, m1, d1 := now.Date()
	today := time.Date(y1, m1, d1, 0, 0, 0, 0, now.Location())
	switch {
	case !t.Before(today):
		return tr("Today")
	case !t.Before(today.AddDate(0, 0, -1)):
		return tr("Yesterday")
	case !t.Before(today.AddDate(0, 0, -7)):
		return tr("Previous 7 days")
	case !t.Before(today.AddDate(0, 0, -30)):
		return tr("Previous 30 days")
	}
	return tr("Older")
}
