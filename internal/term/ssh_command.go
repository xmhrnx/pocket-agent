package term

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

// maxOutput caps a command's output returned to an agent.
const maxOutput = 30000

// RunSSH runs one command on h and returns its combined output, cut to
// maxOutput. Only hosts already trusted are reached.
func RunSSH(ctx context.Context, h Host, known *KnownHosts, command string) (string, error) {
	client, err := dial(ctx, h, known.callback(nil))
	if err != nil {
		return "", err
	}
	defer func() { _ = client.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()
	sess, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer func() { _ = sess.Close() }()
	out, err := sess.CombinedOutput(command)
	return clip(out), exitErr(err)
}

// exitErr words a command's exit status; output is returned either way.
func exitErr(err error) error {
	if ee, ok := errors.AsType[*ssh.ExitError](err); ok {
		return fmt.Errorf("exit status %d", ee.ExitStatus())
	}
	return err
}

func clip(b []byte) string {
	s := strings.ToValidUTF8(string(b), "�")
	if r := []rune(s); len(r) > maxOutput {
		return string(r[:maxOutput/2]) + fmt.Sprintf("\n[… %d characters cut …]\n", len(r)-maxOutput) + string(r[len(r)-maxOutput/2:])
	}
	return s
}
