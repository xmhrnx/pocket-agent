package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/term"
	"github.com/mehran9675/pocket-agent/internal/tools"
	"github.com/xmhrnx/giode/v2/system/pty"
)

// appShell runs agents' commands: on saved SSH hosts, and in the
// device's shell in the conversation's workspace.
type appShell struct {
	a         *App
	hosts     []store.SSHHost
	workspace string
	resolve   func(store.SSHHost) term.Host
	known     *term.KnownHosts
}

func (s appShell) SSH(ctx context.Context, name, command string) (string, error) {
	for _, h := range s.hosts {
		if strings.EqualFold(h.Name, name) || h.ID == name {
			return term.RunSSH(ctx, s.resolve(h), s.known, command)
		}
	}
	var names []string
	for _, h := range s.hosts {
		names = append(names, h.Name)
	}
	if len(names) == 0 {
		return "", errors.New("no SSH hosts are saved; the user adds them in the app's Terminal")
	}
	return "", fmt.Errorf("no saved host named %q; saved hosts: %s", name, strings.Join(names, ", "))
}

func (s appShell) Local(ctx context.Context, command string) (string, error) {
	return term.RunLocal(ctx, pty.DefaultShell(), s.workspace, command)
}

// shellFor is the agents' shell for a turn, made on the UI goroutine.
func (a *App) shellFor(workspace string) appShell {
	hosts := append([]store.SSHHost(nil), a.settings.SSHHosts...)
	// Credentials are read now: the secure store is safe off the UI
	// goroutine, but the host list may change while the run goes on.
	resolved := map[string]term.Host{}
	for _, h := range hosts {
		resolved[h.ID] = a.termHost(h)
	}
	return appShell{
		a: a, hosts: hosts, workspace: workspace, known: a.knownHosts(),
		resolve: func(h store.SSHHost) term.Host { return resolved[h.ID] },
	}
}

// sshHostIndex lists the saved hosts for the system prompt, when the
// turn can use ssh_run.
func (a *App) sshHostIndex(set *tools.Set) [][2]string {
	if !hasTool(set, tools.ToolSSHRun) {
		return nil
	}
	var out [][2]string
	for _, h := range a.settings.SSHHosts {
		out = append(out, [2]string{h.Name, h.User + "@" + h.Addr + portSuffix(h.Port)})
	}
	return out
}

// shellHome is the local shell's home folder, apart from the app's data.
func (a *App) shellHome() string {
	d := filepath.Join(a.st.Dir(), "home")
	_ = os.MkdirAll(d, 0o700)
	return d
}
