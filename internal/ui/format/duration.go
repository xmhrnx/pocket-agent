package format

import (
	"fmt"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"time"
)

func Duration(d time.Duration) string {
	switch {
	case d < time.Second:
		return fmt.Sprintf("%dms", d.Milliseconds())
	case d < time.Minute:
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf(i18n.T("%dm %ds"), int(d.Minutes()), int(d.Seconds())%60)
}
