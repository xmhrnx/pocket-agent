package tools

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/dop251/goja"
)

func javascriptTool() *Tool {
	return &Tool{
		Name:     ToolRunJavaScript,
		Title:    "Run code",
		Icon:     "square-terminal",
		Group:    "Compute",
		Approval: false,
		Description: "Run JavaScript (ES2020, no network or DOM) in a sandbox and return console output and the value of the last expression. " +
			"Use it for data processing, statistics, parsing, simulations and precise computation. " +
			"In agent mode, readFile(path) and writeFile(path, text) access the workspace. Execution is limited to 10 seconds.",
		Schema: object(map[string]any{"code": str("The JavaScript source to run.")}, "code"),
		Run: func(ctx context.Context, env *Env, raw json.RawMessage) Result {
			var a struct {
				Code string `json:"code"`
			}
			_ = json.Unmarshal(raw, &a)
			return runJS(ctx, env, a.Code)
		},
	}
}

func runJS(ctx context.Context, env *Env, code string) Result {
	vm := goja.New()
	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	var out strings.Builder
	logf := func(prefix string) func(goja.FunctionCall) goja.Value {
		return func(call goja.FunctionCall) goja.Value {
			parts := make([]string, len(call.Arguments))
			for i, arg := range call.Arguments {
				parts[i] = jsString(vm, arg)
			}
			if out.Len() < 64<<10 {
				out.WriteString(prefix + strings.Join(parts, " ") + "\n")
			}
			return goja.Undefined()
		}
	}
	console := vm.NewObject()
	_ = console.Set("log", logf(""))
	_ = console.Set("info", logf(""))
	_ = console.Set("warn", logf("warn: "))
	_ = console.Set("error", logf("error: "))
	_ = vm.Set("console", console)
	var changed []string
	if env != nil && env.Workspace != "" {
		_ = vm.Set("readFile", func(p string) (string, error) {
			b, err := readWorkspaceFile(env, p)
			return string(b), err
		})
		_ = vm.Set("writeFile", func(p, text string) error {
			if err := writeWorkspaceFile(env, p, []byte(text)); err != nil {
				return err
			}
			changed = append(changed, filepath.ToSlash(p))
			return nil
		})
	}
	timer := time.AfterFunc(10*time.Second, func() { vm.Interrupt("time limit of 10 seconds exceeded") })
	defer timer.Stop()
	stop := context.AfterFunc(ctx, func() { vm.Interrupt("canceled") })
	defer stop()
	v, err := vm.RunString(code)
	text := out.String()
	if err != nil {
		msg := err.Error()
		if ex, ok := errors.AsType[*goja.Exception](err); ok {
			msg = ex.Error()
		}
		return Result{Text: strings.TrimSpace(text + "\nError: " + msg), IsError: true, Files: changed}
	}
	if v != nil && !goja.IsUndefined(v) && !goja.IsNull(v) {
		text += "=> " + jsString(vm, v)
	}
	if strings.TrimSpace(text) == "" {
		text = "(no output - use console.log to print results)"
	}
	return Result{Text: truncate(text, 20000), Files: changed}
}

func jsString(vm *goja.Runtime, v goja.Value) string {
	if v == nil {
		return "undefined"
	}
	if v.ExportType() == nil {
		return v.String()
	}
	if obj, ok := v.(*goja.Object); ok && obj.ClassName() != "Function" && obj.ClassName() != "Error" {
		if stringify, ok := goja.AssertFunction(vm.Get("JSON").ToObject(vm).Get("stringify")); ok {
			if s, err := stringify(goja.Undefined(), v, goja.Undefined(), vm.ToValue(2)); err == nil && !goja.IsUndefined(s) {
				return s.String()
			}
		}
	}
	return v.String()
}
