package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

// call sends a JSON-RPC request and waits for its response, which may
// come as plain JSON or inside an SSE stream.
func (c *MCPClient) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := c.nextID.Add(1)
	msg := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	resp, err := c.post(ctx, msg)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var rr *rpcResponse
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		rr, err = readRPCFromSSE(resp.Body, id)
	} else {
		rr = &rpcResponse{}
		err = json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(rr)
	}
	if err != nil {
		return nil, err
	}
	if rr.Error != nil {
		return nil, fmt.Errorf("%s: %s", c.cfg.Name, rr.Error.Message)
	}
	return rr.Result, nil
}

func (c *MCPClient) notify(ctx context.Context, method string) {
	resp, err := c.post(ctx, map[string]any{"jsonrpc": "2.0", "method": method})
	if err == nil {
		_ = resp.Body.Close()
	}
}

func (c *MCPClient) post(ctx context.Context, msg any) (*http.Response, error) {
	body, _ := json.Marshal(msg)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-06-18")
	for k, v := range c.cfg.Headers {
		req.Header.Set(k, v)
	}
	c.mu.Lock()
	if c.session != "" {
		req.Header.Set("Mcp-Session-Id", c.session)
	}
	c.mu.Unlock()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if s := resp.Header.Get("Mcp-Session-Id"); s != "" {
		c.mu.Lock()
		c.session = s
		c.mu.Unlock()
	}
	if resp.StatusCode == http.StatusAccepted {
		return resp, nil
	}
	if resp.StatusCode/100 != 2 {
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("%s: unauthorized - add an Authorization header in the server settings", c.cfg.Name)
		}
		return nil, fmt.Errorf("%s: HTTP %d %s", c.cfg.Name, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return resp, nil
}
