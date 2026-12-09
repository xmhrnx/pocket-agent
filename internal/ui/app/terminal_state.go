package app

import (
	"github.com/mehran9675/pocket-agent/internal/term"
	"github.com/xmhrnx/giode/v2"
)

// termTab is an open terminal session: a local shell giode's terminal
// runs, or an SSH session attached to it.
type termTab struct {
	id    int
	title string
	t     *giode.TerminalElement
	sess  term.Session // nil for the local shell
	ended bool
	err   error
	ctrl  bool // the key bar shows its Ctrl combinations
}
