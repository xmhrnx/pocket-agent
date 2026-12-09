package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// checkRequired verifies the arguments object has the schema's required
// keys - the cheap part of validation that catches truncated input.
func checkRequired(schema map[string]any, args json.RawMessage) error {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(args, &obj); err != nil {
		return errors.New("arguments must be a JSON object")
	}
	var missing []string
	for _, k := range requiredKeys(schema) {
		if _, ok := obj[k]; !ok {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("missing required argument(s): %s", strings.Join(missing, ", "))
	}
	return nil
}

// requiredKeys lists a schema's required keys: []string in built-in
// schemas, []any in ones decoded from MCP servers.
func requiredKeys(schema map[string]any) []string {
	switch req := schema["required"].(type) {
	case []string:
		return req
	case []any:
		keys := make([]string, 0, len(req))
		for _, k := range req {
			if s, ok := k.(string); ok {
				keys = append(keys, s)
			}
		}
		return keys
	}
	return nil
}

// object builds a JSON Schema object from properties and required keys.
func object(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

func integer(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}
