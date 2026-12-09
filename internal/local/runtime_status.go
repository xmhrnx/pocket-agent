package local

// RuntimeStatus is what the UI shows about the engine.
type RuntimeStatus struct {
	// Supported is false where no engine can run: iOS builds without
	// the engine linked in, and platforms with no published build.
	Supported bool
	// Builtin is set when the engine is part of the app (iOS, and
	// Google Play builds on Android).
	Builtin bool
	// Installed is the installed version, "" if none.
	Installed string
	// Latest is the newest published version, "" until checked; Size
	// is its download size.
	Latest string
	Size   int64
	// Loaded is the version running in this process, "" until a model
	// is loaded. When it differs from Installed, the update applies on
	// the next launch.
	Loaded string

	Checking    bool
	Downloading bool
	Done        int64
	Err         string
}

// UpdateAvailable reports whether a newer engine than the installed
// one is published.
func (s RuntimeStatus) UpdateAvailable() bool {
	return s.Installed != "" && s.Latest != "" && s.Latest != s.Installed
}

// RestartPending reports whether an installed update waits for the
// next launch.
func (s RuntimeStatus) RestartPending() bool {
	return s.Loaded != "" && s.Installed != "" && s.Loaded != s.Installed && !s.Builtin
}
