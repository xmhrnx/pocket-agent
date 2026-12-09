package app

import (
	"context"

	"github.com/xmhrnx/giode/v2/system/haptic"

	"github.com/xmhrnx/giode/v2"
)

// checkEngine looks for a new engine build at launch and installs it
// when an engine is already installed.
func (a *App) checkEngine() {
	go a.runtime.CheckAndUpdate(context.Background())
}

// installEngine downloads the engine.
func (a *App) installEngine() {
	go func() {
		if err := a.runtime.Install(context.Background()); err == nil && a.runtime.Ready() {
			haptic.Play(haptic.Success)
			a.toast(giode.ToastSuccess, tr("On-device engine installed"))
		}
	}()
}

// engineLabel names the installed engine for summaries.
func (a *App) engineLabel() string {
	s := a.runtime.Status()
	switch {
	case s.Builtin:
		return "llama.cpp"
	case s.Installed != "":
		return "llama.cpp " + s.Installed
	case s.Supported:
		return tr("Not installed")
	}
	return tr("Unavailable")
}
