package ui

import (
	"fmt"

	gkey "gioui.org/io/key"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/terminal"

	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
)

// termView shows a session full screen: giode's terminal, which takes
// the keyboard itself, and a row of the keys phone keyboards lack.
func (a *App) termView(id int, compact bool) widgets.El {
	tab := a.termTab(id)
	if tab == nil {
		return a.pageScaffold("terminal/gone", tr("Terminal"), compact, nil, func() widgets.El {
			return widgets.Text(tr("This session was closed."), theme.SizeBody, theme.T.Muted)
		})
	}
	status := ""
	switch {
	case tab.ended && tab.err != nil:
		status = tab.err.Error()
	case tab.ended:
		status = tr("Session ended")
	}
	header := widgets.Row(widgets.St{Height: 52, Padding: giode.SymmetricInset(8, 0), Gap: 4, Width: -1},
		widgets.IconButton("term/back", "chevron-left", tr("Back"), 22, theme.T.Text, a.back),
		giode.Box(widgets.St{FlexGrow: 1}, widgets.Col(widgets.St{Gap: 0},
			widgets.Line(tab.title, theme.SizeHeadline, theme.T.Text, giode.FontWeightSemiBold),
			widgets.When(status != "", func() widgets.El { return widgets.Line(status, theme.SizeCaption, theme.T.Muted) }))),
		widgets.IconButton("term/paste", "clipboard-paste", tr("Paste"), 19, theme.T.Text2, func() {
			a.win.ReadClipboard(func(text string) { a.Post(func() { tab.t.Paste(text) }) })
		}),
		widgets.IconButton("term/x", "x", tr("Close"), 20, theme.T.Text2, func() {
			a.closeTerm(tab)
			a.back()
		}),
	)
	return widgets.Col(widgets.St{Width: -1, Height: -1},
		widgets.Unselectable(header),
		giode.Box(widgets.St{FlexGrow: 1, Width: -1, FlexDirection: giode.FlexDirectionColumn}, tab.t),
		a.termKeys(tab),
	)
}

// termKeys are the keys phone keyboards lack; Ctrl shows the usual
// Ctrl combinations in their place.
func (a *App) termKeys(tab *termTab) widgets.El {
	t := tab.t
	press := func(name gkey.Name) func() {
		return func() {
			t.Send(terminal.EncodeKey(gkey.Event{Name: name, State: gkey.Press}, t.Emulator().Modes()))
			t.Focus()
		}
	}
	send := func(s string) func() {
		return func() {
			t.Send([]byte(s))
			t.Focus()
		}
	}
	keys := []widgets.El{widgets.Chip("tk/ctrl", "Ctrl", "", tab.ctrl, func() { tab.ctrl = !tab.ctrl })}
	if tab.ctrl {
		for _, c := range "CDZLRAEUWK" {
			c := c
			keys = append(keys, widgets.Chip(fmt.Sprintf("tk/c%c", c), fmt.Sprintf("^%c", c), "", false, func() {
				send(string(rune(c & 0x1f)))()
				tab.ctrl = false
			}))
		}
	} else {
		keys = append(keys,
			widgets.Chip("tk/esc", "Esc", "", false, send("\x1b")),
			widgets.Chip("tk/tab", "Tab", "", false, send("\t")),
			widgets.Chip("tk/up", "↑", "", false, press(gkey.NameUpArrow)),
			widgets.Chip("tk/down", "↓", "", false, press(gkey.NameDownArrow)),
			widgets.Chip("tk/left", "←", "", false, press(gkey.NameLeftArrow)),
			widgets.Chip("tk/right", "→", "", false, press(gkey.NameRightArrow)),
			widgets.Chip("tk/home", "Home", "", false, press(gkey.NameHome)),
			widgets.Chip("tk/end", "End", "", false, press(gkey.NameEnd)),
			widgets.Chip("tk/pgup", "PgUp", "", false, press(gkey.NamePageUp)),
			widgets.Chip("tk/pgdn", "PgDn", "", false, press(gkey.NamePageDown)))
		for _, s := range []string{"|", "/", "-", "~", "$", "&", ">", "*"} {
			keys = append(keys, widgets.Chip("tk/"+s, s, "", false, send(s)))
		}
	}
	sc := a.hscroll("term/keys", func() widgets.El { return widgets.Row(widgets.St{Gap: 6}, keys...) })
	return widgets.Unselectable(giode.Box(widgets.St{Width: -1, Padding: giode.SymmetricInset(8, 6)}, sc))
}
