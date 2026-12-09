// Package term connects terminals: interactive SSH sessions, one-off
// commands over SSH, and the device's own shell.
package term

import (
	"io"
	"net"
	"strconv"
)

// Session is an interactive connection: output to Read, input to Write.
type Session interface {
	io.ReadWriteCloser
	// Resize tells the other end the terminal's size in cells.
	Resize(cols, rows int) error
}

// Host is where to connect and how to sign in.
type Host struct {
	Addr string // host name or IP
	Port int
	User string
	// Password, or Key (an OpenSSH private key), signs in.
	Password string
	Key      []byte
}

// Address is host:port, as known_hosts records it.
func (h Host) Address() string {
	port := h.Port
	if port == 0 {
		port = 22
	}
	return net.JoinHostPort(h.Addr, strconv.Itoa(port))
}
