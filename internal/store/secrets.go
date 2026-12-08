package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mehran9675/pocket-agent/internal/tools"
)

// Secrets is a credential store (the Keychain, Android Keystore, ...).
type Secrets interface {
	Set(name string, value []byte) error
	Get(name string) ([]byte, error)
}

// secretsName is the one entry holding every API key, as JSON.
const secretsName = "api-keys"

// secretVault keeps API keys out of settings.json once the platform's
// credential store has proven to work.
type secretVault struct {
	store Secrets
	mu    sync.Mutex
	// last is the blob most recently written, to skip identical writes.
	last string
}

// UseSecrets moves API keys into sec. It probes sec first and leaves
// keys in settings.json when the store doesn't work (a Linux desktop
// without a keyring), reporting whether it's in use. Call it before
// LoadSettings; it blocks.
func (s *Store) UseSecrets(sec Secrets) bool {
	if _, err := sec.Get(secretsName); err != nil {
		if err := sec.Set(secretsName+".probe", []byte("1")); err != nil {
			return false
		}
		if b, err := sec.Get(secretsName + ".probe"); err != nil || string(b) != "1" {
			return false
		}
	}
	s.vault = &secretVault{store: sec}
	return true
}

// keysOf collects st's API keys and MCP server headers.
func keysOf(st *Settings) map[string]string {
	keys := map[string]string{}
	for _, p := range st.Providers {
		if p.APIKey != "" {
			keys["provider/"+p.ID] = p.APIKey
		}
	}
	if st.Search.APIKey != "" {
		keys["search"] = st.Search.APIKey
	}
	for _, m := range st.MCPServers {
		for h, v := range m.Headers {
			if v != "" {
				keys[mcpHeaderKey(m.ID, h)] = v
			}
		}
	}
	return keys
}

// mcpHeaderKey names an MCP server's header, which may carry a token.
func mcpHeaderKey(serverID, header string) string { return "mcp/" + serverID + "/" + header }

// fillKeys sets the keys found in the vault on st; keys still in the
// file (from before the vault, or a failed write) win.
func (v *secretVault) fillKeys(st *Settings) {
	b, err := v.store.Get(secretsName)
	if err != nil {
		return
	}
	var keys map[string]string
	if json.Unmarshal(b, &keys) != nil {
		return
	}
	v.mu.Lock()
	v.last = string(b)
	v.mu.Unlock()
	for _, p := range st.Providers {
		if p.APIKey == "" {
			p.APIKey = keys["provider/"+p.ID]
		}
	}
	if st.Search.APIKey == "" {
		st.Search.APIKey = keys["search"]
	}
	for _, m := range st.MCPServers {
		for h, val := range m.Headers {
			if val == "" {
				m.Headers[h] = keys[mcpHeaderKey(m.ID, h)]
			}
		}
	}
}

// write stores keys, reporting success.
func (v *secretVault) write(keys map[string]string) bool {
	b, _ := json.Marshal(keys)
	v.mu.Lock()
	defer v.mu.Unlock()
	if string(b) == v.last {
		return true
	}
	if v.store.Set(secretsName, b) != nil {
		return false
	}
	v.last = string(b)
	return true
}

// withoutKeys returns a copy of st with the API keys and MCP header
// values blanked.
func withoutKeys(st *Settings) *Settings {
	c := *st
	c.Providers = make([]*ProviderConfig, len(st.Providers))
	for i, p := range st.Providers {
		pc := *p
		pc.APIKey = ""
		c.Providers[i] = &pc
	}
	c.Search.APIKey = ""
	if st.MCPServers == nil {
		return &c
	}
	c.MCPServers = make([]tools.MCPServer, len(st.MCPServers))
	for i, m := range st.MCPServers {
		if m.Headers != nil {
			blank := make(map[string]string, len(m.Headers))
			for h := range m.Headers {
				blank[h] = ""
			}
			m.Headers = blank
		}
		c.MCPServers[i] = m
	}
	return &c
}

// SetSecret stores a credential under name: in the platform's store when
// it works, else in a private file. An empty value removes it.
func (s *Store) SetSecret(name string, value []byte) error {
	if s.vault != nil {
		return s.vault.store.Set("pocket-agent/"+name, value)
	}
	path := s.secretPath(name)
	if len(value) == 0 {
		_ = os.Remove(path)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, value, 0o600)
}

// Secret reads a credential stored with SetSecret; nil when there is none.
func (s *Store) Secret(name string) []byte {
	if s.vault != nil {
		b, err := s.vault.store.Get("pocket-agent/" + name)
		if err != nil {
			return nil
		}
		return b
	}
	b, _ := os.ReadFile(s.secretPath(name))
	return b
}

func (s *Store) secretPath(name string) string {
	return filepath.Join(s.dir, "secrets", strings.ReplaceAll(name, "/", "_"))
}
