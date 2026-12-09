package app

import (
	"context"
	"errors"
	"io"

	"github.com/xmhrnx/giode/v2/system/files"

	"github.com/xmhrnx/giode/v2"
)

// importModel adds a GGUF model file the user picks.
func (a *App) importModel() {
	go func() {
		picked, err := files.Pick(context.Background(), a.win, files.PickOptions{Types: []string{"gguf"}})
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err != nil {
			a.toast(giode.ToastError, err.Error())
			return
		}
		if len(picked) == 0 {
			return
		}
		f := picked[0]
		defer func() { _ = f.Close() }()
		name := f.Name
		a.toast(giode.ToastInfo, tr("Importing {name}…", "name", name))
		m, err := a.models.Import(name, io.Reader(f))
		if err != nil {
			a.toast(giode.ToastError, err.Error())
			return
		}
		a.toast(giode.ToastSuccess, tr("Imported {name}", "name", m.Name))
	}()
}
