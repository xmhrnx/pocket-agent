package app

import (
	"context"
	"strings"
	"time"

	"github.com/mehran9675/pocket-agent/internal/local"
)

func (a *App) runHFSearch(q string) {
	q = strings.TrimSpace(q)
	if q == "" {
		return
	}
	a.hfBusy, a.hfErr = true, ""
	// Only the latest search's answer is shown; an earlier, slower one
	// mustn't replace it.
	a.hfSearchRun++
	run := a.hfSearchRun
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := local.SearchHF(ctx, q)
		a.Post(func() {
			if run != a.hfSearchRun {
				return
			}
			a.hfBusy = false
			if err != nil {
				a.hfErr = err.Error()
				return
			}
			a.hfResults = res
			if len(res) == 0 {
				a.hfErr = tr("No GGUF models found.")
			}
		})
	}()
}
