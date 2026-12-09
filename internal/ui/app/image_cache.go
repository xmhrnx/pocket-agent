package app

import (
	"image"
	"sync"

	"github.com/mehran9675/pocket-agent/internal/ui/media"
)

const imageCacheSize = 24

// loadedImage is an image being fetched, fetched or failed.
type loadedImage struct {
	img  image.Image
	file string // where its bytes are, for sharing
	err  error
	done bool
}

// imageCache holds decoded images by source, the least recently used
// dropped first.
type imageCache struct {
	mu    sync.Mutex
	items map[string]*loadedImage
	order []string
}

// image returns the image at src - an http(s) URL, or a path inside dir
// - starting to load it the first time; done is false until it loaded
// or failed.
func (a *App) image(src, dir string) *loadedImage {
	c := &a.images
	key := dir + "\x00" + src
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items == nil {
		c.items = map[string]*loadedImage{}
	}
	if it, ok := c.items[key]; ok {
		return it
	}
	it := &loadedImage{}
	c.items[key] = it
	c.order = append(c.order, key)
	if len(c.order) > imageCacheSize {
		delete(c.items, c.order[0])
		c.order = c.order[1:]
	}
	go func() {
		img, file, err := media.LoadImage(src, dir, a.st.Dir())
		c.mu.Lock()
		it.img, it.file, it.err, it.done = img, file, err, true
		c.mu.Unlock()
		a.Post(func() {})
	}()
	return it
}

// state is the image's load state for a row's change token.
func (it *loadedImage) state(c *imageCache) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case !it.done:
		return "loading"
	case it.err != nil:
		return "error"
	}
	return "ok"
}
