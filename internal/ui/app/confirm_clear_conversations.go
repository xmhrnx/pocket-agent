package app

import "github.com/xmhrnx/giode/v2"

func (a *App) confirmClearConversations() {
	a.ask(tr("Delete all conversations?"), tr("This permanently removes every conversation, attachment and workspace file on this device. Settings and models are kept."), tr("Delete all"), true, func() {
		for _, c := range a.convs {
			a.stop(c)
		}
		a.convs = nil
		a.current = nil
		a.st.DeleteAll()
		a.toast(giode.ToastSuccess, tr("All conversations deleted"))
	})
}
