package tools

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
)

// Set is a group of tools offered to a model.
type Set struct {
	byName map[string]*Tool
	order  []string
}

// NewSet builds a set from tools.
func NewSet(tools ...*Tool) *Set {
	s := &Set{byName: map[string]*Tool{}}
	for _, t := range tools {
		s.Add(t)
	}
	return s
}

// Add adds or replaces a tool.
func (s *Set) Add(t *Tool) {
	if _, ok := s.byName[t.Name]; !ok {
		s.order = append(s.order, t.Name)
	}
	s.byName[t.Name] = t
}

// Get returns the tool named name.
func (s *Set) Get(name string) (*Tool, bool) {
	if s == nil {
		return nil, false
	}
	t, ok := s.byName[name]
	return t, ok
}

// Len counts the tools.
func (s *Set) Len() int {
	if s == nil {
		return 0
	}
	return len(s.order)
}

// Tools lists the tools in insertion order.
func (s *Set) Tools() []*Tool {
	if s == nil {
		return nil
	}
	out := make([]*Tool, 0, len(s.order))
	for _, n := range s.order {
		out = append(out, s.byName[n])
	}
	return out
}

// Specs lists the tools for a model request.
func (s *Set) Specs() []llm.ToolSpec {
	var out []llm.ToolSpec
	for _, t := range s.Tools() {
		out = append(out, t.Spec())
	}
	return out
}
