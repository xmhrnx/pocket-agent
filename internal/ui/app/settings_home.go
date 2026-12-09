package app

import (
	"fmt"
)

func skillsSummary(a *App) string {
	n, on := len(a.skills.List()), len(a.enabledSkills())
	if n == 0 {
		return tr("None installed")
	}
	return fmt.Sprintf(tr("%d of %d on"), on, n)
}

func fontScaleIdx(f float64) int {
	switch {
	case f == 0 || (f > 0.95 && f < 1.05):
		return 1
	case f < 1:
		return 0
	}
	return 2
}

func engineSummary(a *App) string {
	if !a.engine.Available() {
		return a.engineLabel()
	}
	if a.settings.Local.ContextSize < 0 {
		return tr("{engine} · model's full context", "engine", a.engineLabel())
	}
	return fmt.Sprintf(tr("%s · %dK context"), a.engineLabel(), a.settings.Local.ContextSize/1024)
}
