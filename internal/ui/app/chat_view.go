package app

import (
	"fmt"

	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
)

type chatView struct {
	a *App
	// list builds only the rows on screen; rows are this frame's.
	list *giode.LazyListElement
	rows []msgRow
	// jumpToBottom scrolls to the newest message on the next frame.
	jumpToBottom bool
	// composerH is the floating composer's height in dp, from the last
	// frame: the list leaves that much room below its last row.
	composerH float32
}

func newChatView(a *App) *chatView {
	v := &chatView{a: a}
	// Anchored to the bottom: follows a streaming reply until the user
	// scrolls up, and resumes when they scroll back down.
	v.list = giode.LazyList(
		func() int { return len(v.rows) },
		func(i int) any { return v.rows[i].Key },
		func(i int) giode.Element { return v.row(i) },
		widgets.St{ScrollBar: scrollBar()},
	).
		Version(func(i int) any {
			last := i == len(v.rows)-1
			return fmt.Sprint(v.rows[i].Token, "|", v.rows[i].Gap, "|", v.bottomPad(last))
		}).
		Anchor(giode.LazyAnchorBottom)
	return v
}

// messageRows flattens the conversation into list rows.
func (v *chatView) messageRows() []msgRow {
	a := v.a
	c := a.current
	var rows []msgRow
	for i, m := range c.Messages {
		mr := a.messageRows(c, m, i == len(c.Messages)-1)
		if len(mr) > 0 {
			mr[0].Gap = 22 // between messages
			if i == 0 {
				mr[0].Gap = 8
			}
		}
		rows = append(rows, mr...)
	}
	a.pruneTextParts()
	return rows
}

// bottomPad is the room under a row: under the last one, enough to
// scroll it above the floating composer.
func (v *chatView) bottomPad(last bool) int {
	if !last {
		return 0
	}
	return int(v.composerH) + 8
}
