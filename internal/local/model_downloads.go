package local

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var dlClient = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: time.Minute}}

// Start downloads a model in the background, resuming a partial file.
func (s *Store) Start(meta Installed, rawURL string) {
	s.mu.Lock()
	if _, busy := s.downloads[meta.File]; busy {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	d := &Download{File: meta.File, Name: meta.Name, Total: meta.Size, cancel: cancel}
	s.downloads[meta.File] = d
	s.mu.Unlock()
	s.changed()
	go func() {
		err := s.download(ctx, d, rawURL)
		s.mu.Lock()
		switch {
		case err == nil:
			meta.Size = d.Total
			meta.Added = time.Now()
			s.manifest[meta.File] = meta
			s.saveLocked()
			delete(s.downloads, meta.File)
		case errors.Is(err, context.Canceled):
			delete(s.downloads, meta.File)
		default:
			d.Err = err
		}
		s.mu.Unlock()
		s.changed()
	}()
}

// Dismiss clears a failed download.
func (s *Store) Dismiss(file string) {
	s.mu.Lock()
	delete(s.downloads, file)
	s.mu.Unlock()
	s.changed()
}
