package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/term"
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/pty"
)

// newTermTab makes a terminal in the app's monospace font.
func (a *App) newTermTab(title string) *termTab {
	a.nextTerm++
	tab := &termTab{id: a.nextTerm, title: title}
	tab.t = giode.Terminal().FontFamily(theme.FontMono).Label(title).
		OnTitle(func(t string) {
			if t != "" {
				tab.title = t
			}
		}).
		OnExit(func(_ int, err error) { tab.ended, tab.err = true, err })
	return tab
}

// showTerm adds a session and shows it.
func (a *App) showTerm(tab *termTab) {
	a.terms = append(a.terms, tab)
	a.navigate(fmt.Sprintf("terminal/session/%d", tab.id))
	tab.t.Focus()
}

// connectHost opens a shell on a saved host.
func (a *App) connectHost(h store.SSHHost) {
	a.toast(giode.ToastInfo, tr("Connecting to {name}…", "name", h.Name))
	th, known := a.termHost(h), a.knownHosts()
	go func() {
		sess, err := term.DialSSH(context.Background(), th, known, a.trustPrompt, 80, 24)
		a.Post(func() {
			if err != nil {
				a.toast(giode.ToastError, tr("Couldn't connect: {error}", "error", err))
				return
			}
			tab := a.newTermTab(h.Name)
			tab.sess = sess
			tab.t.Attach(sess).OnResize(func(cols, rows int) { _ = sess.Resize(cols, rows) })
			go func() {
				_, err := io.Copy(tab.t, sess)
				a.Post(func() {
					tab.ended = true
					if err != nil && !errors.Is(err, io.EOF) {
						tab.err = err
					}
				})
			}()
			a.showTerm(tab)
		})
	}()
}

// openLocalShell starts the device's shell in its own home folder.
func (a *App) openLocalShell() {
	tab := a.newTermTab(tr("Local shell"))
	// The tab owns the shell's lifetime: closing it hangs the shell up.
	cmd := exec.Command(pty.DefaultShell()) //nolint:gosec,noctx // G204: running the user's shell is the feature; no context outlives the tab
	cmd.Dir = a.shellHome()
	cmd.Env = append(os.Environ(), "HOME="+cmd.Dir)
	if err := tab.t.Start(cmd); err != nil {
		a.toast(giode.ToastError, err.Error())
		return
	}
	a.showTerm(tab)
}

func (a *App) termTab(id int) *termTab {
	for _, t := range a.terms {
		if t.id == id {
			return t
		}
	}
	return nil
}

func (a *App) closeTerm(tab *termTab) {
	_ = tab.t.Close()
	if tab.sess != nil {
		_ = tab.sess.Close()
	}
	for i, t := range a.terms {
		if t == tab {
			a.terms = append(a.terms[:i], a.terms[i+1:]...)
			break
		}
	}
}
