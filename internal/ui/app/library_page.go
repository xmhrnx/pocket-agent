package app

import (
	"fmt"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/local"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
	"github.com/xmhrnx/giode/v2"
)

// askDeleteModel confirms and deletes an installed model.
func (a *App) askDeleteModel(m local.Installed, ref store.ModelRef) {
	a.ask(tr("Delete {name}?", "name", m.Name), fmt.Sprintf(tr("Frees %s. You can download it again later."), tools.HumanBytes(m.Size)), tr("Delete"), true, func() {
		if strings.HasSuffix(a.engine.Loaded(), m.File) {
			a.engine.Unload()
		}
		if err := a.models.Delete(m.File); err != nil {
			a.toast(giode.ToastError, err.Error())
			return
		}
		if a.settings.DefaultModel == ref {
			a.settings.DefaultModel = store.ModelRef{}
			a.ensureDefaultModel()
			a.saveSettings()
		}
	})
}

func (a *App) retryDownload(file string) {
	a.models.Dismiss(file)
	for _, m := range local.Catalog {
		if m.File == file {
			a.models.Start(local.Installed{File: m.File, Name: m.Name, Repo: m.Repo, Size: m.Size, Context: m.Context, Reasoning: m.Reasoning}, m.URL())
			return
		}
	}
}
