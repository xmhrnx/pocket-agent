package app

import (
	"fmt"
)

var (
	repeatWindows      = []int{0, 64, 128, 256, 512, 1024, -1}
	repeatWindowLabels = []string{key("Off"), "64", "128", "256", "512", "1024", key("Whole chat")}
)

// fmtOff formats v, or "Off" when it equals off.
func fmtOff(format string, off float64) func(float64) string {
	return func(v float64) string {
		if v == off {
			return tr("Off")
		}
		return fmt.Sprintf(format, v)
	}
}

// noReplyLimit is the reply length slider's "no limit" stop.
const noReplyLimit = 16384 + 256
