package store

// settingsVersion is the current Settings.Version.
const settingsVersion = 2

// upgrade applies the one-time changes to settings saved by older
// versions.
func (s *Settings) upgrade() {
	if s.Version < 2 {
		// Replies had a 2048-token default; now they run until done.
		if s.Local.MaxTokens == 2048 {
			s.Local.MaxTokens = 0
		}
	}
	s.Version = settingsVersion
}
