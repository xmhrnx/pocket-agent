package gguf

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// writeGGUF writes a GGUF v3 header with a token list and kvs.
func writeGGUF(t *testing.T, kvs map[string]string) string {
	t.Helper()
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	str := func(s string) { w(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	w(uint32(3))
	w(uint64(0))
	w(uint64(3 + len(kvs)))
	str("general.architecture")
	w(uint32(ggufString))
	str("qwen3")
	str("qwen3.context_length")
	w(uint32(ggufUint32))
	w(uint32(40960))
	str("tokenizer.ggml.tokens")
	w(uint32(ggufArray))
	w(uint32(ggufString))
	w(uint64(3))
	for _, s := range []string{"a", "bc", "<think>"} {
		str(s)
	}
	for k, v := range kvs {
		str(k)
		w(uint32(ggufString))
		str(v)
	}
	path := filepath.Join(t.TempDir(), "m.gguf")
	if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestChatTemplateFromGGUF(t *testing.T) {
	path := writeGGUF(t, map[string]string{templateKey: "{% if enable_thinking %}<think>{% endif %}"})
	tmpl, err := ChatTemplate(path)
	if err != nil || !TemplateThinks(tmpl) {
		t.Fatalf("template %q, %v", tmpl, err)
	}
	tmpl, err = ChatTemplate(writeGGUF(t, map[string]string{templateKey: "{{ messages }}"}))
	if err != nil || TemplateThinks(tmpl) {
		t.Fatalf("plain template %q read as thinking, %v", tmpl, err)
	}
	if tmpl, err = ChatTemplate(writeGGUF(t, nil)); err != nil || tmpl != "" {
		t.Fatalf("no template: %q, %v", tmpl, err)
	}
}
