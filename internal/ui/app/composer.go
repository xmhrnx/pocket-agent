package app

import (
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
)

// pendingAttachment is a file being imported into the composer.
type pendingAttachment struct {
	id   int
	name string
	att  store.Attachment
	err  error
	done bool
}

type composer struct {
	// dictation stops the running speech recognition, nil when idle;
	// dictationRun counts recognitions so a stopped one's late results
	// are told apart.
	dictation    func()
	dictationRun int
	a            *App
	in           *input.Input
	pending      []*pendingAttachment
	nextID       int
	thumbs       map[string]image.Image
	// full shows the message being written full screen.
	full bool
	// floating is set while the composer is laid out over a
	// conversation: the chat view positions it, so it adds no margin.
	floating bool
	// chips scrolls this frame's chipEls sideways.
	chips   *scroll.Scroll
	chipEls []widgets.El
}

func newComposer(a *App) *composer {
	c := &composer{a: a, thumbs: map[string]image.Image{}}
	// Grows from one to eight lines. With a hardware keyboard Enter
	// sends and Shift+Enter starts a new line; phones send with the
	// button.
	c.in = giode.Input.Text(tr("Message Pocket Agent"), inputStyles(false)).
		Lines(1, 8).SubmitOn(giode.SubmitEnterUnlessShift).Label(tr("Message"))
	c.in.Submit(func(string) { c.submit() })
	c.chips = giode.Scroll(c.chipView,
		widgets.St{ScrollBar: giode.ScrollBar{Hidden: true}}).Axis(giode.Horizontal)
	return c
}

// inputStyles styles the message field, in the composer or full screen.
func inputStyles(full bool) widgets.St {
	st := widgets.St{
		Background: "transparent", BorderColor: "transparent", Padding: giode.Inset{Top: 6, Bottom: 6, Left: 4, Right: 4},
		Color: "theme.text", FontSize: theme.SizeBody,
	}
	if full {
		st.Height = -1
	}
	return st
}

// setFull switches between the composer and the full-screen editor,
// keeping the text.
func (c *composer) setFull(on bool) {
	c.full = on
	c.in.Styles(inputStyles(on))
	if on {
		c.in.Lines(1, 0)
		c.in.Focus()
	} else {
		c.in.Lines(1, 8)
	}
}

func (c *composer) reset() {
	c.in.SetText("")
	c.pending = nil
}

func (c *composer) focus() {
	if !isMobile() {
		c.in.Focus()
	}
}

func (c *composer) load(text string, atts []store.Attachment) {
	c.in.SetText(text)
	c.pending = nil
	for _, at := range atts {
		c.nextID++
		c.pending = append(c.pending, &pendingAttachment{id: c.nextID, name: at.Name, att: at, done: true})
	}
	c.in.Focus()
}
