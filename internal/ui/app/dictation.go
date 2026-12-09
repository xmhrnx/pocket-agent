package app

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2/media/dictate"

	"github.com/xmhrnx/giode/v2/system/haptic"

	"github.com/xmhrnx/giode/v2"
)

// dictationSupported reports whether speech input is available (Giode
// implements it on Android and iOS).
func dictationSupported() bool { return isMobile() }

func (c *composer) startDictation() {
	ctx, cancel := context.WithCancel(context.Background())
	c.dictation = cancel
	c.dictationRun++
	run := c.dictationRun
	// Results that arrive once this recognition was stopped or replaced
	// are dropped: a final one still follows a stop, and would put sent
	// text back in the composer.
	active := func() bool { return c.dictation != nil && c.dictationRun == run }
	prefix := c.in.Text()
	if prefix != "" {
		prefix += " "
	}
	haptic.Play(haptic.Light)
	go func() {
		defer cancel()
		defer c.a.Post(func() {
			if active() {
				c.dictation = nil
			}
		})
		results, err := dictate.Start(ctx, c.a.win, "")
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				c.a.toast(giode.ToastError, tr("Dictation unavailable: {error}", "error", err))
			}
			return
		}
		for r := range results {
			text := prefix + r.Text
			c.a.Post(func() {
				if active() {
					c.in.SetText(text)
				}
			})
			if r.Final {
				return
			}
		}
	}()
}

func (c *composer) stopDictation() {
	if c.dictation != nil {
		c.dictation()
		c.dictation = nil
	}
}
