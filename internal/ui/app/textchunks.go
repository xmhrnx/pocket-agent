package app

import (
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// textEnv changes with the settings that change how text lays out.
func (a *App) textEnv() string {
	return fmt.Sprintf("|%g|%d", a.settings.FontScale, i18n.Version())
}

// textSize is the body text size for replies.
func (a *App) textSize() float32 {
	scale := a.settings.FontScale
	if scale == 0 {
		scale = 1
	}
	return float32(theme.SizeBody * scale)
}
