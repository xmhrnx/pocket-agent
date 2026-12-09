package app

import (
	"image"
	"os"

	"github.com/mehran9675/pocket-agent/internal/docs"
	"github.com/mehran9675/pocket-agent/internal/store"
)

func (c *composer) thumb(att store.Attachment) image.Image {
	if img, ok := c.thumbs[att.ID]; ok {
		return img
	}
	var img image.Image
	if f, err := os.Open(c.a.st.AttachmentPath(att.ID)); err == nil {
		if full, _, err := image.Decode(f); err == nil {
			img = docs.Thumbnail(full, 160)
		}
		_ = f.Close()
	}
	c.thumbs[att.ID] = img
	return img
}
