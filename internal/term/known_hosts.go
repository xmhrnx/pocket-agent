package term

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
)

// TrustFunc decides about a host key seen for the first time, given its
// SHA256 fingerprint; it may block while it asks the user.
type TrustFunc func(host, fingerprint string) bool

// KnownHosts remembers the host keys the user trusted, in a file.
type KnownHosts struct {
	Path string
	mu   sync.Mutex
}

// ErrHostKeyChanged is returned when a host shows a different key than
// the one trusted before - a reinstalled server, or someone in between.
var ErrHostKeyChanged = errors.New("the host's key changed since you last connected; if you expected that, forget the host's key in its settings and connect again")

// callback checks host keys against the file, asking trust about new
// ones; with trust nil, new hosts are refused.
func (k *KnownHosts) callback(trust TrustFunc) ssh.HostKeyCallback {
	return func(hostname string, _ net.Addr, key ssh.PublicKey) error {
		entry := key.Type() + " " + ssh.FingerprintSHA256(key)
		k.mu.Lock()
		known, ok := k.lookup(hostname)
		k.mu.Unlock()
		switch {
		case ok && known == entry:
			return nil
		case ok:
			return ErrHostKeyChanged
		case trust == nil:
			return fmt.Errorf("%s isn't a trusted host yet: connect to it once from the Terminal to check and trust its key", hostname)
		case !trust(hostname, ssh.FingerprintSHA256(key)):
			return errors.New("the host's key wasn't trusted")
		}
		k.mu.Lock()
		defer k.mu.Unlock()
		f, err := os.OpenFile(k.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(f, "%s %s\n", hostname, entry); err != nil {
			_ = f.Close()
			return err
		}
		return f.Close()
	}
}

func (k *KnownHosts) lookup(hostname string) (string, bool) {
	b, err := os.ReadFile(k.Path)
	if err != nil {
		return "", false
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		if h, rest, ok := strings.Cut(sc.Text(), " "); ok && h == hostname {
			return rest, true
		}
	}
	return "", false
}

// Forget drops the trusted key of host (host:port).
func (k *KnownHosts) Forget(hostport string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	b, err := os.ReadFile(k.Path)
	if err != nil {
		return
	}
	var out []string
	for l := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		if h, _, _ := strings.Cut(l, " "); h != hostport && l != "" {
			out = append(out, l)
		}
	}
	_ = os.WriteFile(k.Path, []byte(strings.Join(out, "\n")+"\n"), 0o600)
}
