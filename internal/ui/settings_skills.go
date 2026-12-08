package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/system/files"

	"github.com/mehran9675/pocket-agent/internal/skills"
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
)

func (a *App) skillsBody() widgets.El {
	list := a.skills.List()
	var rows []widgets.El
	for _, s := range list {
		name := s.Name
		on := !slices.Contains(a.settings.DisabledSkills, name)
		rows = append(rows, widgets.ListRow("skill/"+name, "book-open", "#a78bfa", name, firstSentence(s.Description),
			widgets.Toggle("skill/t/"+name, on, func(v bool) { a.setSkillEnabled(name, v) }),
			func() { a.navigate("settings/skill/" + name) }))
	}
	urlIn := a.input("skills/url", "https://github.com/…/SKILL.md or a .zip link", "", func(i *input.Input) { i.Keyboard(giode.KeyboardURL) })
	kids := []widgets.El{
		widgets.Text(tr("Skills teach models how to do specific tasks: a SKILL.md with a name, a description of when to use it and instructions, plus any files it needs. Chats and agents see the enabled skills and load one when a task calls for it."), theme.SizeFootnote, theme.T.Muted),
	}
	if len(rows) > 0 {
		kids = append(kids, widgets.Col(widgets.St{Gap: 0, Width: -1}, widgets.SectionLabel(fmt.Sprintf(tr("Installed · %d"), len(list))), widgets.Group(rows...)))
	}
	kids = append(kids, widgets.Col(widgets.St{Gap: 0, Width: -1}, widgets.SectionLabel(tr("Add a skill")), widgets.Card(widgets.St{Gap: 12},
		widgets.Row(widgets.St{Gap: 10, Width: -1, Wrap: giode.WrapWrap},
			widgets.Button("skills/file", tr("Install from file"), "upload", widgets.BtnSecondary, a.installSkillFile),
			widgets.Button("skills/new", tr("Create a skill"), "plus", widgets.BtnSecondary, func() { a.navigate("settings/skill/" + newSkillRoute) })),
		widgets.Text(tr("A .zip with a SKILL.md inside, or a SKILL.md on its own."), theme.SizeFootnote, theme.T.Muted),
		urlIn,
		widgets.Button("skills/url/go", tr("Install from link"), "download", widgets.BtnPrimary, func() {
			u := strings.TrimSpace(urlIn.Text())
			if !strings.HasPrefix(u, "http") {
				a.toast(giode.ToastWarning, tr("Enter a link to a SKILL.md or a .zip"))
				return
			}
			a.toast(giode.ToastInfo, tr("Downloading skill…"))
			go func() {
				s, err := a.skills.InstallURL(context.Background(), u)
				a.Post(func() {
					if err != nil {
						a.toast(giode.ToastError, err.Error())
						return
					}
					urlIn.SetText("")
					a.skillInstalled(s)
				})
			}()
		}))))
	return widgets.Col(widgets.St{Gap: 16, Width: -1}, kids...)
}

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
