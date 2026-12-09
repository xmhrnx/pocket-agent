package app

func (a *App) setChatTool(name string, on bool) {
	out := a.settings.ChatTools[:0:0]
	for _, n := range a.settings.ChatTools {
		if n != name {
			out = append(out, n)
		}
	}
	if on {
		out = append(out, name)
	}
	a.settings.ChatTools = out
	a.saveSettings()
}
