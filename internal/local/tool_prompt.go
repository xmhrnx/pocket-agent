package local

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

func toolPrompt(tools []llm.ToolSpec) string {
	var b strings.Builder
	b.WriteString("\n\n# Tools\n\nYou may call these tools when they help. To call one, reply with a single block:\n")
	b.WriteString("<tool_call>\n{\"name\": \"tool_name\", \"arguments\": {...}}\n</tool_call>\n")
	b.WriteString("and stop; the result arrives in the next message. Write a normal answer when no tool is needed.\n\nAvailable tools:\n")
	for _, t := range tools {
		schema, _ := json.Marshal(t.Schema)
		fmt.Fprintf(&b, "- %s: %s\n  arguments schema: %s\n", t.Name, t.Description, schema)
	}
	return b.String()
}
