package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
)

// moveToFolder puts c in the folder with id ("" for none).
func (a *App) moveToFolder(c *store.Conversation, id string) {
	c.Folder = id
	c.Version++
	a.st.SaveConversation(c)
	if f := a.settings.Folder(id); f != nil && f.Collapsed {
		f.Collapsed = false
		a.saveSettings()
	}
}

// deleteFolder removes a folder; its conversations go back to the list.
func (a *App) deleteFolder(f *store.Folder) {
	for _, c := range a.convs {
		if c.Folder == f.ID {
			a.moveToFolder(c, "")
		}
	}
	for i, x := range a.settings.Folders {
		if x == f {
			a.settings.Folders = append(a.settings.Folders[:i], a.settings.Folders[i+1:]...)
			break
		}
	}
	a.saveSettings()
}

// folderName names c's folder for menus.
func folderName(a *App, c *store.Conversation) string {
	if f := a.settings.Folder(c.Folder); f != nil {
		return tr("In {folder}", "folder", f.Name)
	}
	return ""
}
