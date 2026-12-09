// Package media finds and decodes media embedded in message content.
package media

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// MaxImageSide bounds a decoded image's longer side, keeping a few
// photos from filling the phone's memory.
const MaxImageSide = 2048

// LoadImage reads and decodes src, downloading a URL into the cache
// folder so it can be shared and survives restarts.
func LoadImage(src, dir, dataDir string) (image.Image, string, error) {
	var file string
	var err error
	if IsWebURL(src) {
		file, err = cachedDownload(dataDir, src)
	} else {
		file, err = ResolvePath(src, dir)
	}
	if err != nil {
		return nil, "", err
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, "", err
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, "", fmt.Errorf("not an image this app can show: %w", err)
	}
	return Resize(img, MaxImageSide), file, nil
}

// Resize scales img down so its longer side is at most side pixels.
func Resize(img image.Image, side int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= side && h <= side {
		return img
	}
	if w >= h {
		h, w = h*side/w, side
	} else {
		w, h = w*side/h, side
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}
