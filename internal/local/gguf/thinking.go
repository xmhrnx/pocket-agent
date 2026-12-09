package gguf

import "strings"

// TemplateThinks reports whether a chat template has a thinking block
// the app can split out and switch: <think> tags, or Qwen3's
// enable_thinking switch.
func TemplateThinks(tmpl string) bool {
	return strings.Contains(tmpl, "<think>") || strings.Contains(tmpl, "enable_thinking")
}
