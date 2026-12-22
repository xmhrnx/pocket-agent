//go:build android && !play

package appupdate

import "github.com/xmhrnx/giode/autoupdate"

// Available reports whether this build can offer GitHub APK updates.
func Available() bool { return !autoupdate.Managed() }
