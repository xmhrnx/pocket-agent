package local

import (
	"context"
)

// Download is an in-flight download.
type Download struct {
	File  string
	Name  string
	Done  int64
	Total int64
	// Speed in bytes per second, smoothed.
	Speed float64
	Err   error

	cancel context.CancelFunc
}

// Progress returns 0..1.
func (d Download) Progress() float32 {
	if d.Total <= 0 {
		return 0
	}
	return float32(float64(d.Done) / float64(d.Total))
}
