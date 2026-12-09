// Package docs turns files a user attaches - or a page a tool fetches -
// into something a model can read: plain text for documents (PDF,
// Word, Excel, PowerPoint, HTML, Markdown, code, CSV, JSON) and
// resized JPEG/PNG bytes for images.
package docs

import (
	"bytes"
	"errors"
	"github.com/mehran9675/pocket-agent/internal/docs/office"
	"image"
	_ "image/gif" // registers GIF with image.Decode
	"net/http"
	"path"
	"strings"
	"unicode/utf8"

	_ "golang.org/x/image/webp" // registers WebP with image.Decode
)

// Kind classifies an attachment.
type Kind string

// The attachment kinds.
const (
	KindImage    Kind = "image"
	KindDocument Kind = "document"
)

// Result is an extracted attachment.
type Result struct {
	Kind Kind
	// MIME of Data for images; the source type for documents.
	MIME string
	// Text is the document's text.
	Text string
	// Data holds the image prepared for a vision model.
	Data []byte
	// Pages counts PDF pages or slides, when known.
	Pages int
	// Thumb is a small preview of an image.
	Thumb image.Image
}

// ErrUnsupported is returned for binary formats with no extractor.
var ErrUnsupported = errors.New("this file type can't be read")

// MaxImageSide is the longest side images are scaled down to; vision
// models downscale beyond this anyway, and it keeps requests small.
const MaxImageSide = 1568

// maxImagePixels bounds the images decoded: 200 megapixels, well past
// phone cameras.
const maxImagePixels = 200_000_000

// Extract reads the attachment named name.
func Extract(name string, data []byte) (*Result, error) {
	ext := strings.ToLower(path.Ext(name))
	mime := http.DetectContentType(data)
	switch {
	case ext == ".pdf" || strings.HasPrefix(mime, "application/pdf"):
		text, pages, err := PDFText(data)
		if err != nil {
			return nil, err
		}
		return &Result{Kind: KindDocument, MIME: "application/pdf", Text: text, Pages: pages}, nil
	case ext == ".docx":
		text, err := office.WordText(data)
		return docResult("application/vnd.openxmlformats-officedocument.wordprocessingml.document", text, 0, err)
	case ext == ".xlsx":
		text, err := office.SpreadsheetText(data)
		return docResult("application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", text, 0, err)
	case ext == ".pptx":
		text, n, err := office.SlidesText(data)
		return docResult("application/vnd.openxmlformats-officedocument.presentationml.presentation", text, n, err)
	case ext == ".heic" || ext == ".heif":
		return nil, errors.New("HEIC photos can't be decoded yet - export the photo as JPEG")
	case strings.HasPrefix(mime, "image/") || isImageExt(ext):
		img, data, mt, err := PrepareImage(data)
		if err != nil {
			return nil, err
		}
		return &Result{Kind: KindImage, MIME: mt, Data: data, Thumb: Thumbnail(img, 160)}, nil
	case ext == ".html" || ext == ".htm" || strings.HasPrefix(mime, "text/html"):
		title, text := HTMLText(data)
		if title != "" {
			text = "# " + title + "\n\n" + text
		}
		return &Result{Kind: KindDocument, MIME: "text/html", Text: text}, nil
	}
	if isText(data) {
		return &Result{Kind: KindDocument, MIME: "text/plain", Text: string(data)}, nil
	}
	return nil, ErrUnsupported
}

func docResult(mime, text string, pages int, err error) (*Result, error) {
	if err != nil {
		return nil, err
	}
	return &Result{Kind: KindDocument, MIME: mime, Text: text, Pages: pages}, nil
}

func isImageExt(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return true
	}
	return false
}

// isText reports whether data looks like UTF-8 text.
func isText(data []byte) bool {
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
		// Don't fail on a rune cut at the boundary.
		for i := 0; i < 3 && !utf8.Valid(sample); i++ {
			sample = sample[:len(sample)-1]
		}
	}
	if !utf8.Valid(sample) {
		return false
	}
	return !bytes.ContainsRune(sample, 0)
}
