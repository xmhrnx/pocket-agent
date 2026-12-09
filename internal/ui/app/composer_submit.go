package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2/system/haptic"
)

func (c *composer) submit() {
	if c.busy() {
		return
	}
	var atts []store.Attachment
	for _, p := range c.pending {
		if p.err == nil {
			atts = append(atts, p.att)
		}
	}
	text := c.in.Text()
	if text == "" && len(atts) == 0 {
		return
	}
	c.stopDictation()
	c.reset()
	haptic.Play(haptic.Light)
	if isMobile() {
		c.a.win.HideKeyboard()
	}
	c.a.send(text, atts)
}
