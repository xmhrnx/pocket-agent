package store

import (
	"strings"
)

// SSHHost is a computer reached over SSH. Its password, if it has one,
// is a secret named "ssh/<ID>"; with UseKey the app's own key signs in.
type SSHHost struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Addr   string `json:"addr"`
	Port   int    `json:"port,omitempty"`
	User   string `json:"user"`
	UseKey bool   `json:"useKey,omitempty"`
}

// SSHHost returns the host with the given ID or name, nil if none.
func (s *Settings) SSHHost(idOrName string) *SSHHost {
	for i := range s.SSHHosts {
		if h := &s.SSHHosts[i]; h.ID == idOrName || strings.EqualFold(h.Name, idOrName) {
			return h
		}
	}
	return nil
}
