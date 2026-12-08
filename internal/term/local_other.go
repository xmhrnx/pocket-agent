//go:build !((linux || darwin || freebsd) && !ios)

package term

import (
	"context"
	"errors"
)

// LocalShell reports whether this platform can run a local shell.
const LocalShell = false

// RunLocal is unavailable here: iOS doesn't let apps start programs.
func RunLocal(ctx context.Context, shell, dir, command string) (string, error) {
	return "", errors.New("this device can't run programs; use a computer over SSH instead")
}
