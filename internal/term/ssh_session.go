package term

import (
	"context"
	"io"

	"golang.org/x/crypto/ssh"
)

// sshSession is an interactive shell on a host.
type sshSession struct {
	client *ssh.Client
	sess   *ssh.Session
	stdin  io.WriteCloser
	out    *io.PipeReader
}

// DialSSH opens a shell on h in a cols x rows terminal.
func DialSSH(ctx context.Context, h Host, known *KnownHosts, trust TrustFunc, cols, rows int) (Session, error) {
	client, err := dial(ctx, h, known.callback(trust))
	if err != nil {
		return nil, err
	}
	sess, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 115200, ssh.TTY_OP_OSPEED: 115200}
	if err := sess.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = client.Close()
		return nil, err
	}
	stdin, err := sess.StdinPipe()
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	pr, pw := io.Pipe()
	sess.Stdout, sess.Stderr = pw, pw
	if err := sess.Shell(); err != nil {
		_ = client.Close()
		return nil, err
	}
	go func() {
		err := sess.Wait()
		_ = client.Close()
		if err == nil {
			err = io.EOF
		}
		pw.CloseWithError(err)
	}()
	return &sshSession{client: client, sess: sess, stdin: stdin, out: pr}, nil
}

func (s *sshSession) Read(p []byte) (int, error)  { return s.out.Read(p) }
func (s *sshSession) Write(p []byte) (int, error) { return s.stdin.Write(p) }
func (s *sshSession) Resize(cols, rows int) error { return s.sess.WindowChange(rows, cols) }
func (s *sshSession) Close() error {
	_ = s.sess.Close()
	return s.client.Close()
}
