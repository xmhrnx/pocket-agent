//go:build !android || play

package appupdate

// Available reports whether this build can offer GitHub APK updates.
func Available() bool { return false }
