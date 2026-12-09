// Package store holds Pocket Agent's data model and persists it as JSON
// files in the app's private data directory.
package store

import (
	"crypto/rand"
	"encoding/hex"
)

// NewID returns a random identifier.
func NewID() string {
	var b [10]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
