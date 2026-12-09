package app

import (
	"fmt"
)

// The limits offered, in thousands of tokens; 0 is automatic.
var (
	cloudLimits = []int{32, 64, 128, 200, 500, 1000}
	localLimits = []int{0, 2, 4, 8, 16, 32}
)

// tokensLabel shows a limit given in thousands of tokens: 128K, 1M.
func tokensLabel(k int) string {
	if k >= 1000 && k%1000 == 0 {
		return fmt.Sprintf("%dM", k/1000)
	}
	return fmt.Sprintf("%dK", k)
}

func compressionSummary(a *App) string {
	cfg := a.settings.Compression
	if !cfg.Enabled {
		return tr("Off")
	}
	local := tr("Auto")
	if cfg.LocalLimit > 0 {
		local = tokensLabel(cfg.LocalLimit)
	}
	return tr("Cloud {cloud} · on-device {local}", "cloud", tokensLabel(cfg.Cloud()/1000), "local", local)
}
