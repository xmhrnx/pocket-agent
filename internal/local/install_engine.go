package local

import (
	"context"
	"errors"
)

// Install downloads the latest build (checking first if needed),
// verifies its checksum and makes it the installed engine.
func (r *Runtime) Install(ctx context.Context) error {
	r.mu.Lock()
	if r.installing {
		r.mu.Unlock()
		return nil
	}
	r.installing = true
	ctx, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	r.mu.Unlock()
	defer func() {
		cancel()
		r.mu.Lock()
		r.installing = false
		r.mu.Unlock()
	}()

	if r.Status().Latest == "" {
		if err := r.Check(ctx); err != nil {
			return err
		}
	}
	r.mu.Lock()
	f, version := r.latest, r.st.Latest
	r.mu.Unlock()
	if f == nil || version == r.Status().Installed {
		return nil
	}
	r.update(func(s *RuntimeStatus) { s.Downloading, s.Done, s.Err = true, 0, "" })
	err := r.download(ctx, f, version)
	r.update(func(s *RuntimeStatus) {
		s.Downloading = false
		switch {
		case err == nil:
			s.Installed = version
		case errors.Is(err, context.Canceled):
		default:
			s.Err = err.Error()
		}
	})
	return err
}

// Cancel stops a download.
func (r *Runtime) Cancel() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
}

// CheckAndUpdate runs at launch: it checks for a new build and, when an
// engine is installed, installs the update. A first install waits for
// the user.
func (r *Runtime) CheckAndUpdate(ctx context.Context) {
	r.mu.Lock()
	local := r.local
	r.mu.Unlock()
	if local != "" {
		return
	}
	if err := r.Check(ctx); err != nil {
		return
	}
	if r.Status().UpdateAvailable() {
		_ = r.Install(ctx)
	}
}
