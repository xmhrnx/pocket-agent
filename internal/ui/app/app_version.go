package app

import giodeapp "github.com/xmhrnx/giode/v2/app"

func appVersion() string {
	if giodeapp.AppVersion != "" {
		return giodeapp.AppVersion
	}
	return "1.0.0"
}
