package ui

import (
	"context"
	"errors"
	"io"

	"github.com/xmhrnx/giode/v2/system/files"

	"github.com/xmhrnx/giode/v2"
)

func (a *App) importModel() {
	go func() {
		files, err := files.Pick(context.Background(), a.win, files.PickOptions{Types: []string{"gguf"}})
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err != nil {
			a.toast(giode.ToastError, err.Error())
			return
		}
		if len(files) == 0 {
			return
		}
		f := files[0]
		defer f.Close()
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
