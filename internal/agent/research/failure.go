package research

import (
	"context"
	"errors"

	"github.com/mehran9675/pocket-agent/internal/store"
)

func (r *Runner) fail(err error) error {
	if errors.Is(err, context.Canceled) {
		r.update(func(s *store.Research) { s.Phase = store.PhaseCanceledPart })
		return err
	}
	r.update(func(s *store.Research) { s.Phase = store.PhaseFailed })
	return err
}
