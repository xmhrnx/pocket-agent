package app

import (
	"github.com/mehran9675/pocket-agent/internal/agent"
)

func promptTitle(id string) string {
	for _, d := range agent.PromptDefs {
		if string(d.ID) == id {
			return tr(d.Title)
		}
	}
	return id
}
