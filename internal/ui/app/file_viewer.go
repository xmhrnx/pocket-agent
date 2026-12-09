package app

import (
	"os"
	"time"
)

// viewedFile is the file the file viewer shows, kept between frames
// while its size and modification time stay the same. text is cut
// short for very large files.
type viewedFile struct {
	path string
	size int64
	mod  time.Time
	text string
	err  error
}

// readViewed reads path for the file viewer, from disk only when it has
// changed since the last frame.
func (a *App) readViewed(path string) (*viewedFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	v := &a.viewed
	if v.path != path || v.size != info.Size() || !v.mod.Equal(info.ModTime()) {
		b, err := os.ReadFile(path)
		text := string(b)
		if len(text) > 400_000 {
			text = text[:400_000] + tr("\n\n… (truncated)")
		}
		*v = viewedFile{path: path, size: info.Size(), mod: info.ModTime(), text: text, err: err}
	}
	return v, v.err
}
