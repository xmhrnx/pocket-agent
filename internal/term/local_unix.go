//go:build (linux || darwin || freebsd) && !ios

package term

import (
	"context"
	"os"
	"os/exec"
)

// LocalShell reports whether this platform can run a local shell.
const LocalShell = true

// RunLocal runs command with the device's shell in dir and returns its
// combined output, cut to maxOutput.
func RunLocal(ctx context.Context, shell, dir, command string) (string, error) {
	cmd := exec.CommandContext(ctx, shell, "-c", command) //nolint:gosec // G204: running the agent's command line in the device shell is the feature
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+dir)
	out, err := cmd.CombinedOutput()
	return clip(out), err
}
