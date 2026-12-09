package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/term"
)

// knownHosts is the trusted SSH host keys.
func (a *App) knownHosts() *term.KnownHosts {
	if a.known == nil {
		a.known = &term.KnownHosts{Path: a.st.KnownHostsPath()}
	}
	return a.known
}

// sshKey returns the app's SSH private key, nil until one was made.
func (a *App) sshKey() []byte { return a.st.Secret(store.SSHKeyName) }

// sshPublicKey is the authorized_keys line for the app's key, "" if
// none. It's cached: the Terminal page shows it every frame, and the
// secure store is slow to read.
func (a *App) sshPublicKey() string {
	if a.sshPub != nil {
		return *a.sshPub
	}
	line := ""
	if k := a.sshKey(); len(k) > 0 {
		if pub, err := term.PublicKey(k, "pocket-agent"); err == nil {
			line = pub
		}
	}
	a.sshPub = &line
	return line
}

// termHost is how to reach a saved host.
func (a *App) termHost(h store.SSHHost) term.Host {
	th := term.Host{Addr: h.Addr, Port: h.Port, User: h.User, Password: string(a.st.Secret("ssh/" + h.ID))}
	if h.UseKey {
		th.Key = a.sshKey()
	}
	return th
}

// trustPrompt asks the user, on the UI goroutine, whether to trust a
// host's key; it blocks the calling goroutine until they answer.
func (a *App) trustPrompt(host, fingerprint string) bool {
	answer := make(chan bool, 1)
	a.Post(func() {
		a.askOr(tr("Trust this computer?"),
			tr("First connection to {host}. Its key fingerprint is {fingerprint}. Trust it only if it matches the computer's own; you won't be asked again.", "host", host, "fingerprint", fingerprint),
			tr("Trust"), false, func() { answer <- true }, func() { answer <- false })
	})
	return <-answer
}
