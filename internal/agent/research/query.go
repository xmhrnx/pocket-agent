package research

import (
	"context"
	"fmt"
	"github.com/mehran9675/pocket-agent/internal/agent"
	"strings"
	"sync"
	"time"

	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

func (r *Runner) setQuery(query string, fn func(q *store.ResearchQuery)) {
	r.update(func(s *store.Research) {
		for i := range s.Queries {
			if s.Queries[i].Query == query {
				fn(&s.Queries[i])
			}
		}
	})
}

// investigate searches one query, reads the best new results and takes
// notes.
func (r *Runner) investigate(ctx context.Context, question, query string, pages int) {
	r.setQuery(query, func(q *store.ResearchQuery) { q.Status = "searching" })
	results, err := tools.Search(ctx, r.Search, query, 10)
	if err != nil {
		r.setQuery(query, func(q *store.ResearchQuery) { q.Status = "failed" })
		return
	}
	r.setQuery(query, func(q *store.ResearchQuery) { q.Status, q.Found = "reading", len(results) })
	r.update(func(s *store.Research) {
		if s.Phase == store.PhaseSearching {
			s.Phase = store.PhaseReading
		}
	})
	var picked []tools.Source
	r.mu.Lock()
	for _, res := range results {
		if len(picked) >= pages {
			break
		}
		if _, dup := r.seen[res.URL]; dup || res.URL == "" {
			continue
		}
		r.seen[res.URL] = -1 // claimed
		picked = append(picked, res)
	}
	r.mu.Unlock()

	var wg sync.WaitGroup
	for _, src := range picked {
		wg.Add(1)
		go func(src tools.Source) {
			defer wg.Done()
			fctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			page, err := tools.Fetch(fctx, src.URL)
			cancel()
			text := src.Snippet
			title := src.Title
			if err == nil && len(strings.TrimSpace(page.Text)) > 200 {
				text = page.Text
				if page.Title != "" {
					title = page.Title
				}
			}
			if strings.TrimSpace(text) == "" {
				return
			}
			limit := 14000
			if r.Small {
				limit = 3500
			}
			if rr := []rune(text); len(rr) > limit {
				text = string(rr[:limit])
			}
			extracted, err := r.complete(ctx, r.Prompts.Get(agent.PromptResearchExtract),
				fmt.Sprintf("Question: %s\n\nSource: %s (%s)\n\n<page>\n%s\n</page>\n\n"+
					"Write the facts, figures, dates, names and short quotes from this page that help answer the question, as terse bullet points (at most 12). "+
					"Note the publication date if visible. If nothing is relevant, reply exactly NONE.", question, title, src.URL, text), 900)
			if err != nil || strings.TrimSpace(extracted) == "" || strings.HasPrefix(strings.TrimSpace(extracted), "NONE") {
				return
			}
			r.mu.Lock()
			idx := r.nextSI
			r.nextSI++
			r.seen[src.URL] = idx
			r.notes = append(r.notes, note{source: idx, question: question, text: strings.TrimSpace(extracted)})
			r.mu.Unlock()
			r.update(func(s *store.Research) {
				// Sources are appended in index order under the lock above,
				// but updates may interleave; place by index.
				for len(s.Sources) <= idx {
					s.Sources = append(s.Sources, tools.Source{})
				}
				s.Sources[idx] = tools.Source{Title: title, URL: src.URL}
				s.Notes++
			})
			r.setQuery(query, func(q *store.ResearchQuery) { q.Read++ })
		}(src)
	}
	wg.Wait()
	r.setQuery(query, func(q *store.ResearchQuery) { q.Status = "done" })
}
