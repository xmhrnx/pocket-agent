package app

import (
	"context"
	"errors"
	"io"

	"github.com/xmhrnx/giode/v2/system/files"

	"github.com/mehran9675/pocket-agent/internal/skills"
	"github.com/xmhrnx/giode/v2"
)

// maxSkillFile is the largest skill file installed from the device.
const maxSkillFile = 8 << 20

// installSkillFile installs a skill from a file the user picks.
func (a *App) installSkillFile() {
	go func() {
		picked, err := files.Pick(context.Background(), a.win, files.PickOptions{})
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
		data, err := io.ReadAll(io.LimitReader(f, maxSkillFile+1))
		_ = f.Close() // read-only
		if err == nil && len(data) > maxSkillFile {
			err = errors.New(tr("The file is larger than 8 MB"))
		}
		var s *skills.Skill
		if err == nil {
			s, err = a.skills.Install(f.Name, data)
		}
		a.Post(func() {
			if err != nil {
				a.toast(giode.ToastError, err.Error())
				return
			}
			a.skillInstalled(s)
		})
	}()
}

// skillInstalled turns a newly installed skill on.
func (a *App) skillInstalled(s *skills.Skill) {
	a.setSkillEnabled(s.Name, true)
	a.toast(giode.ToastSuccess, tr("Installed {name}", "name", s.Name))
}
