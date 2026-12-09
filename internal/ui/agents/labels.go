package agents

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// Name is how an agent is shown: built-in ones in the app's
// language, unless the user renamed them.
func Name(ag *store.Agent) string {
	if ag.Builtin {
		return i18n.T(ag.Name)
	}
	return ag.Name
}

func Description(ag *store.Agent) string {
	if ag.Builtin {
		return i18n.T(ag.Description)
	}
	return ag.Description
}

func Starters(ag *store.Agent) []string {
	if ag.Builtin {
		out := make([]string, len(ag.Starters))
		for i, label := range ag.Starters {
			out[i] = i18n.T(label)
		}
		return out
	}
	return ag.Starters
}
