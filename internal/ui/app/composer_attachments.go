package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2"
)

// addPending shows a file being imported; resolvePending completes it.
// UI goroutine.
func (c *composer) addPending(name string) *pendingAttachment {
	c.nextID++
	p := &pendingAttachment{id: c.nextID, name: name}
	c.pending = append(c.pending, p)
	return p
}

func (c *composer) resolvePending(p *pendingAttachment, att store.Attachment, err error) {
	p.done, p.att, p.err = true, att, err
	if err != nil {
		c.a.toast(giode.ToastError, p.name+": "+err.Error())
		c.remove(p)
	}
}

func (c *composer) remove(p *pendingAttachment) {
	for i, x := range c.pending {
		if x == p {
			c.pending = append(c.pending[:i], c.pending[i+1:]...)
			return
		}
	}
}

func (c *composer) busy() bool {
	for _, p := range c.pending {
		if !p.done {
			return true
		}
	}
	return false
}
