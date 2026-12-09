package app

// Post runs fn on the UI goroutine.
func (a *App) Post(fn func()) { a.win.Post(fn) }
