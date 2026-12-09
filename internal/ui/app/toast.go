package app

import (
	"github.com/xmhrnx/giode/v2"
)

func (a *App) toast(kind giode.ToastKind, msg string) { a.toasts.Show(kind, msg) }
