package app

import (
	"strconv"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2"
)

var agentIcons = []string{"bot", "telescope", "code", "database", "pen-line", "flask-conical", "lightbulb", "wand-sparkles", "book-open", "hammer", "brain", "globe"}

var agentColors = []string{"#7c83ff", "#38bdf8", "#34d399", "#f59e0b", "#f472b6", "#fb7185", "#a78bfa", "#2dd4bf"}

func (a *App) saveAgent(ag *store.Agent) {
	k := "agent/" + ag.ID + "/"
	if v := strings.TrimSpace(a.input(k+"name", "", ag.Name).Text()); v != "" {
		ag.Name = v
	}
	ag.Description = strings.TrimSpace(a.input(k+"desc", "", ag.Description).Text())
	ag.Instructions = strings.TrimSpace(a.input(k+"instr", "", ag.Instructions).Text())
	// Blank or 0 is no limit.
	if v := strings.TrimSpace(a.input(k+"steps", "", stepsText(ag.MaxSteps)).Text()); v == "" {
		ag.MaxSteps = 0
	} else if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		ag.MaxSteps = n
	}
	if n, err := strconv.Atoi(strings.TrimSpace(a.input(k+"budget", "", strconv.Itoa(ag.Budget()/1000)).Text())); err == nil && n > 0 {
		ag.TokenBudget = n
	}
	var starters []string
	for l := range strings.SplitSeq(a.input(k+"starters", "", strings.Join(ag.Starters, "\n")).Text(), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			starters = append(starters, l)
		}
	}
	ag.Starters = starters
	a.st.SaveAgents(a.agents)
	a.toast(giode.ToastSuccess, tr("Agent saved"))
}

// stepsText is the step limit's field text: blank for no limit.
func stepsText(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}
