package tools

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// MCPServer configures a remote Model Context Protocol server reached
// over Streamable HTTP. (Phones can't spawn stdio servers.)
type MCPServer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
	// Headers carries authentication, e.g. Authorization: Bearer ....
	Headers map[string]string `json:"headers,omitempty"`
}

// MCPClient talks to one MCP server.
type MCPClient struct {
	cfg     MCPServer
	http    *http.Client
	mu      sync.Mutex
	session string
	ready   bool
	nextID  atomic.Int64
}

// NewMCPClient returns a client for cfg; it connects lazily.
func NewMCPClient(cfg MCPServer) *MCPClient {
	return &MCPClient{cfg: cfg, http: &http.Client{Timeout: 90 * time.Second}}
}
