package media

import (
	"path"
	"regexp"
	"strings"
)

// The kinds of media a reply can show.
const (
	Image = "image"
	Video = "video"
	Audio = "audio"
)

// Part is a piece of a reply: Markdown text, or an image, video or
// audio file that stood on a line of its own.
type Part struct {
	Text string
	// kind is "" or a media kind (Image, Video, Audio);
	// Source and Alt describe the media.
	Kind, Source, Alt string
}

// mediaLine matches a line holding only Markdown images or links:
// ![alt](src) or [alt](src), optionally with a title.
var mediaLine = regexp.MustCompile(`^\s*(?:!?\[[^\]]*\]\(\s*<?[^)\s>]+>?(?:\s+"[^"]*")?\s*\)\s*)+$`)

var mediaItem = regexp.MustCompile(`(!?)\[([^\]]*)\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)

// Kind classifies a file or URL by its extension.
func Kind(src string) string {
	p := src
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	switch strings.ToLower(path.Ext(p)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp":
		return Image
	case ".mp4", ".mov", ".m4v", ".webm", ".mkv", ".avi", ".3gp":
		return Video
	case ".mp3", ".m4a", ".aac", ".wav", ".ogg", ".oga", ".opus", ".flac":
		return Audio
	}
	return ""
}

// Split splits Markdown at lines that hold only images, or links
// to video or audio, outside code blocks, so they can be shown as media
// rather than text. Markdown images whose address has no image
// extension still count as images.
func Split(s string) []Part {
	if !strings.Contains(s, "](") {
		return []Part{{Text: s}}
	}
	var parts []Part
	var text strings.Builder
	flush := func() {
		if strings.TrimSpace(text.String()) != "" {
			parts = append(parts, Part{Text: text.String()})
		}
		text.Reset()
	}
	fence := ""
	for _, line := range strings.SplitAfter(s, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			switch {
			case fence == "":
				fence = t[:3]
			case strings.HasPrefix(t, fence):
				fence = ""
			}
		}
		if fence != "" || !mediaLine.MatchString(t) {
			text.WriteString(line)
			continue
		}
		var media []Part
		for _, m := range mediaItem.FindAllStringSubmatch(t, -1) {
			kind := Kind(m[3])
			if m[1] == "!" && kind == "" {
				kind = Image
			}
			if kind == "" || (m[1] != "!" && kind == Image) && !strings.HasPrefix(m[3], "http") {
				media = nil // an ordinary link: the line stays text
				break
			}
			media = append(media, Part{Kind: kind, Source: m[3], Alt: m[2]})
		}
		if len(media) == 0 {
			text.WriteString(line)
			continue
		}
		flush()
		parts = append(parts, media...)
	}
	flush()
	if len(parts) == 0 {
		return []Part{{Text: s}}
	}
	return parts
}
