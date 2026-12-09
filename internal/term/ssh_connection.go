package term

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

func (h Host) config(cb ssh.HostKeyCallback) (*ssh.ClientConfig, error) {
	var auth []ssh.AuthMethod
	if len(h.Key) > 0 {
		signer, err := ssh.ParsePrivateKey(h.Key)
		if err != nil {
			return nil, fmt.Errorf("the SSH key can't be read: %w", err)
		}
		auth = append(auth, ssh.PublicKeys(signer))
	}
	if h.Password != "" {
		auth = append(auth, ssh.Password(h.Password),
			ssh.KeyboardInteractive(func(_, _ string, qs []string, _ []bool) ([]string, error) {
				answers := make([]string, len(qs))
				for i := range answers {
					answers[i] = h.Password
				}
				return answers, nil
			}))
	}
	if len(auth) == 0 {
		return nil, errors.New("set a password or use the app's SSH key for this host")
	}
	return &ssh.ClientConfig{User: h.User, Auth: auth, HostKeyCallback: cb, Timeout: 20 * time.Second}, nil
}

func dial(ctx context.Context, h Host, cb ssh.HostKeyCallback) (*ssh.Client, error) {
	cfg, err := h.config(cb)
	if err != nil {
		return nil, err
	}
	d := net.Dialer{Timeout: 20 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", h.Address())
	if err != nil {
		return nil, err
	}
	// The handshake has no deadline of its own (it may wait on trust
	// asking the user), so cancelling ctx ends it.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	c, chans, reqs, err := ssh.NewClientConn(conn, h.Address(), cfg)
	if err != nil {
		_ = conn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	return ssh.NewClient(c, chans, reqs), nil
}
