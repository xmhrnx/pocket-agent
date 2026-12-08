package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mehran9675/pocket-agent/internal/llm"
)

func TestEvaluate(t *testing.T) {
	cases := map[string]string{
		"1+2*3":            "7",
		"(1+2)*3":          "9",
		"2^3^2":            "512",
		"-2^2":             "-4",
		"sqrt(16)+abs(-2)": "6",
		"5!":               "120",
		"max(1, 7, 3)":     "7",
		"10 % 4":           "2",
		"1e3/4":            "250",
	}
	for in, want := range cases {
		v, err := Evaluate(in)
		if err != nil || FormatNumber(v) != want {
			t.Errorf("%s = %v (%v), want %s", in, FormatNumber(v), err, want)
		}
	}
	if _, err := Evaluate("2 +"); err == nil {
		t.Error("expected error")
	}
}

func TestJavaScriptAndWorkspace(t *testing.T) {
	env := &Env{Workspace: t.TempDir()}
	set := NewSet(Builtins()...)
	res := set.Run(context.Background(), env, llm.ToolCall{Name: "run_javascript", Args: json.RawMessage(`{"code":"writeFile('a/b.txt','hi'); console.log([1,2].map(x=>x*2)); 6*7"}`)})
	if res.IsError || !strings.Contains(res.Text, "[\n  2,\n  4\n]") || !strings.Contains(res.Text, "=> 42") {
		t.Fatalf("js result: %+v", res)
	}
	res = set.Run(context.Background(), env, llm.ToolCall{Name: "read_file", Args: json.RawMessage(`{"path":"../../a/b.txt"}`)})
	if res.Text != "hi" {
		t.Fatalf("read_file escaped or failed: %+v", res)
	}
	res = set.Run(context.Background(), env, llm.ToolCall{Name: "list_files", Args: json.RawMessage(`{}`)})
	if res.Text != "a/\na/b.txt (2 B)" {
		t.Fatalf("list_files: %+v", res)
	}
	res = set.Run(context.Background(), env, llm.ToolCall{Name: "write_file", Args: json.RawMessage(`{"path":"x.md"}`)})
	if !res.IsError || !strings.Contains(res.Text, "content") {
		t.Fatalf("missing arg not reported: %+v", res)
	}
	res = set.Run(context.Background(), env, llm.ToolCall{Name: "run_javascript", Args: json.RawMessage(`{"code":"while(true){}"`)})
	if !res.IsError || !strings.Contains(res.Text, "INVALID_JSON") {
		t.Fatalf("invalid json not reported: %+v", res)
	}
}

func TestWorkspaceSymlinkEscape(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("s3cret"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := &Env{Workspace: t.TempDir()}
	if err := os.Symlink(outside, filepath.Join(env.Workspace, "link")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	set := NewSet(Builtins()...)
	run := func(name, args string) Result {
		return set.Run(context.Background(), env, llm.ToolCall{Name: name, Args: json.RawMessage(args)})
	}
	if res := run("read_file", `{"path":"link/secret.txt"}`); !res.IsError || strings.Contains(res.Text, "s3cret") {
		t.Fatalf("read through a symlink out of the workspace: %+v", res)
	}
	if res := run("write_file", `{"path":"link/new.txt","content":"x"}`); !res.IsError {
		t.Fatalf("wrote through a symlink out of the workspace: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(outside, "new.txt")); err == nil {
		t.Fatal("file created outside the workspace")
	}
	if res := run("run_javascript", `{"code":"readFile('link/secret.txt')"}`); !res.IsError {
		t.Fatalf("javascript read through a symlink: %+v", res)
	}
	if res := run("delete_file", `{"path":"/"}`); !res.IsError {
		t.Fatalf("deleted the workspace: %+v", res)
	}
}

func TestRequiredFromDecodedSchema(t *testing.T) {
	var schema map[string]any
	if err := json.Unmarshal([]byte(`{"type":"object","required":["q"]}`), &schema); err != nil {
		t.Fatal(err)
	}
	if err := checkRequired(schema, json.RawMessage(`{}`)); err == nil || !strings.Contains(err.Error(), "q") {
		t.Fatalf("missing key not reported: %v", err)
	}
}

func TestFetchRefusesLocalAddresses(t *testing.T) {
	for _, u := range []string{"http://127.0.0.1/", "http://localhost:8080/x", "http://192.168.1.1/", "http://169.254.169.254/latest/meta-data/", "http://[::1]/", "http://100.64.0.1/"} {
		if _, err := Fetch(context.Background(), u); err == nil || !strings.Contains(err.Error(), "local network") {
			t.Errorf("%s: %v", u, err)
		}
	}
}
