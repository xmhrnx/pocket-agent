package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func (s *Store) download(ctx context.Context, d *Download, rawURL string) error {
	if !validName(d.File) {
		return fmt.Errorf("bad file name %q", d.File)
	}
	part := filepath.Join(s.dir, d.File+".part")
	var have int64
	if info, err := os.Stat(part); err == nil {
		have = info.Size()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	resp, err := dlClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("couldn't connect to Hugging Face - check your internet connection and try again")
	}
	defer func() { _ = resp.Body.Close() }()
	flags := os.O_CREATE | os.O_WRONLY
	switch resp.StatusCode {
	case http.StatusPartialContent:
		flags |= os.O_APPEND
	case http.StatusOK:
		have = 0
		flags |= os.O_TRUNC
	case http.StatusRequestedRangeNotSatisfiable:
		// Already complete.
		return os.Rename(part, filepath.Join(s.dir, d.File))
	case http.StatusUnauthorized, http.StatusForbidden:
		return errors.New("this model is gated on Hugging Face - accept its license there, or pick another")
	default:
		return fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > 0 {
		s.mu.Lock()
		d.Total = have + resp.ContentLength
		s.mu.Unlock()
	}
	f, err := os.OpenFile(part, flags, 0o600)
	if err != nil {
		return err
	}
	buf := make([]byte, 256<<10)
	done := have
	last, lastDone := time.Now(), done
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				_ = f.Close()
				return fmt.Errorf("couldn't save the model (is the device full?): %w", werr)
			}
			done += int64(n)
		}
		if now := time.Now(); now.Sub(last) > 400*time.Millisecond || rerr != nil {
			s.mu.Lock()
			d.Done = done
			inst := 0.0
			if secs := now.Sub(last).Seconds(); secs > 0 {
				inst = float64(done-lastDone) / secs
			}
			if d.Speed == 0 {
				d.Speed = inst
			} else {
				d.Speed = d.Speed*0.7 + inst*0.3
			}
			s.mu.Unlock()
			last, lastDone = now, done
			s.changed()
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = f.Close()
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(part, filepath.Join(s.dir, d.File))
}
