package research

import (
	"context"
	"errors"
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/agent"
	"sync"
	"time"

	"github.com/mehran9675/pocket-agent/internal/store"
)

// Run executes the research and streams the report.
func (r *Runner) Run(ctx context.Context) error {
	r.seen = map[string]int{}
	sp := r.spec()
	t0 := time.Now()
	defer func() {
		r.Observer.Usage(r.usage)
		r.update(func(s *store.Research) { s.Elapsed = time.Since(t0) })
	}()
	r.update(func(s *store.Research) {
		s.Phase, s.Started, s.Rounds = store.PhasePlanning, t0, sp.rounds
	})

	today := time.Now().Format("2 January 2006")
	ctxNote := ""
	if r.Context != "" {
		ctxNote = "\n\nEarlier conversation, for context:\n" + r.Context
	}
	raw, err := r.complete(ctx, r.Prompts.Get(agent.PromptResearchPlan)+" Today is "+today+".",
		fmt.Sprintf(`Research request: %s%s

Break it into %d focused sub-questions that together answer it thoroughly, each with a web search query (concise, keyword style, include years for time-sensitive topics).
Reply with JSON: {"goal": "one sentence restating what the final report must answer", "queries": [{"question": "...", "query": "..."}]}`,
			r.Question, ctxNote, sp.questions), 1500)
	if err != nil {
		return r.fail(err)
	}
	p, err := parsePlan(raw)
	if err != nil || len(p.Queries) == 0 {
		// Fall back to searching the question itself.
		p = plan{Goal: r.Question}
		p.Queries = append(p.Queries, struct {
			Question string `json:"question"`
			Query    string `json:"query"`
		}{r.Question, r.Question})
	}
	r.update(func(s *store.Research) {
		s.Goal = p.Goal
		for _, q := range p.Queries {
			s.Queries = append(s.Queries, store.ResearchQuery{Question: q.Question, Query: q.Query, Status: "pending", Round: 1})
		}
	})

	pending := p.Queries
	for round := 1; round <= sp.rounds && len(pending) > 0; round++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rd := round
		r.update(func(s *store.Research) { s.Phase, s.Round = store.PhaseSearching, rd })
		var wg sync.WaitGroup
		sem := make(chan struct{}, 3)
		for _, q := range pending {
			wg.Add(1)
			sem <- struct{}{}
			go func(question, query string) {
				defer wg.Done()
				defer func() { <-sem }()
				r.investigate(ctx, question, query, sp.pages)
			}(q.Question, q.Query)
		}
		wg.Wait()
		if round == sp.rounds || sp.followups == 0 || ctx.Err() != nil {
			break
		}
		r.update(func(s *store.Research) { s.Phase = store.PhaseReflecting })
		next, err := r.reflect(ctx, p.Goal, sp.followups)
		if err != nil {
			break
		}
		// The model may call it done only once the run is deep enough.
		r.mu.Lock()
		read := len(r.notes)
		r.mu.Unlock()
		if next.Done && round >= sp.minRounds && read >= sp.targetSources {
			break
		}
		pending = next.Queries
		r.update(func(s *store.Research) {
			for _, q := range next.Queries {
				s.Queries = append(s.Queries, store.ResearchQuery{Question: q.Question, Query: q.Query, Status: "pending", Round: rd + 1})
			}
		})
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.mu.Lock()
	n := len(r.notes)
	r.mu.Unlock()
	if n == 0 {
		return r.fail(errors.New("no usable sources were found - check web search in Settings, or rephrase the question"))
	}
	r.update(func(s *store.Research) { s.Phase = store.PhaseWriting })
	if err := r.write(ctx, p.Goal); err != nil {
		return r.fail(err)
	}
	r.update(func(s *store.Research) { s.Phase = store.PhaseDone })
	return nil
}
