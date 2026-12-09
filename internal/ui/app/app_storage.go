package app

import (
	"time"
)

// SaveAll flushes everything to disk; call when going to background.
func (a *App) SaveAll() {
	done := make(chan struct{})
	go func() {
		a.st.Flush()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}

func (a *App) saveSettings() { a.st.SaveSettings(a.settings) }
