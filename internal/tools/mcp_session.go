package tools

import (
	"context"
)

func (c *MCPClient) connect(ctx context.Context) error {
	c.mu.Lock()
	ready := c.ready
	c.mu.Unlock()
	if ready {
		return nil
	}
	_, err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "pocket-agent", "version": "1.0.0"},
	})
	if err != nil {
		return err
	}
	c.notify(ctx, "notifications/initialized")
	c.mu.Lock()
	c.ready = true
	c.mu.Unlock()
	return nil
}
