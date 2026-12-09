package tools

import (
	"context"
	"encoding/json"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

// Run executes the named tool, validating its JSON arguments first.
func (s *Set) Run(ctx context.Context, env *Env, call llm.ToolCall) (res Result) {
	t, ok := s.Get(call.Name)
	if !ok {
		return Errorf("unknown tool %q", call.Name)
	}
	args := call.Args
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}
	if !json.Valid(args) {
		return Errorf("INVALID_JSON: the arguments for %s were not valid JSON; call the tool again with a complete JSON object", call.Name)
	}
	if err := checkRequired(t.Schema, args); err != nil {
		return Errorf("%s: %v", call.Name, err)
	}
	defer func() {
		if r := recover(); r != nil {
			res = Errorf("%s crashed: %v", call.Name, r)
		}
	}()
	return t.Run(ctx, env, args)
}
