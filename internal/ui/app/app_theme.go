package app

import (
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
)

// SystemThemeChanged follows the platform's light/dark switch when the
// theme is set to System. Run it on the UI goroutine.
func (a *App) SystemThemeChanged(_ bool) {
	if a.settings.Theme == "system" {
		a.Theme()
	}
}

// Theme re-applies the theme from settings.
func (a *App) Theme() {
	theme.ApplyTheme(a.settings.Theme, a.settings.Accent)
}
