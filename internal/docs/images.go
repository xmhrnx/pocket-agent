package docs

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/draw"
)

// PrepareImage decodes an image and re-encodes it at most MaxImageSide
// on its longest side: PNG when it has transparency or is small,
// JPEG otherwise.
func PrepareImage(data []byte) (image.Image, []byte, string, error) {
	// A small file can declare a huge image; decoding it would take all
	// the memory.
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
		return nil, nil, "", fmt.Errorf("the image is too large (%d x %d)", cfg.Width, cfg.Height)
	}
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil, "", fmt.Errorf("can't decode the image: %w", err)
	}
	b := img.Bounds()
	scaled := img
	if b.Dx() > MaxImageSide || b.Dy() > MaxImageSide {
		scaled = resize(img, MaxImageSide)
	} else if format == "jpeg" || format == "png" {
		mt := "image/" + format
		return img, data, mt, nil
	}
	var buf bytes.Buffer
	if format == "png" && len(data) < 1<<20 {
		if err := png.Encode(&buf, scaled); err != nil {
			return nil, nil, "", err
		}
		return scaled, buf.Bytes(), "image/png", nil
	}
	if err := jpeg.Encode(&buf, scaled, &jpeg.Options{Quality: 85}); err != nil {
		return nil, nil, "", err
	}
	return scaled, buf.Bytes(), "image/jpeg", nil
}

// Thumbnail scales img to fit side x side.
func Thumbnail(img image.Image, side int) image.Image {
	if img == nil {
		return nil
	}
	return resize(img, side)
}

func resize(img image.Image, side int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= side && h <= side {
		return img
	}
	if w >= h {
		h = max(1, h*side/w)
		w = side
	} else {
		w = max(1, w*side/h)
		h = side
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}
