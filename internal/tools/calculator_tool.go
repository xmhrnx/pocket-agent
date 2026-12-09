package tools

import (
	"context"
	"encoding/json"
	"github.com/mehran9675/pocket-agent/internal/tools/calculator"
)

func calculatorTool() *Tool {
	return &Tool{
		Name:  ToolCalculator,
		Title: "Calculator",
		Icon:  "calculator",
		Group: "Compute",
		Description: "Evaluate an arithmetic expression exactly instead of computing in your head. " +
			"Supports + - * / % ^ !, parentheses, pi, e and sqrt, abs, ln, log, log2, exp, sin, cos, tan, asin, acos, atan, floor, ceil, round, min, max, pow.",
		Schema: object(map[string]any{"expression": str("The expression, e.g. (1.07^10 - 1) * 2500")}, "expression"),
		Run: func(_ context.Context, _ *Env, raw json.RawMessage) Result {
			var a struct {
				Expression string `json:"expression"`
			}
			_ = json.Unmarshal(raw, &a)
			v, err := calculator.Evaluate(a.Expression)
			if err != nil {
				return Errorf("can't evaluate %q: %v", a.Expression, err)
			}
			return Result{Text: a.Expression + " = " + calculator.FormatNumber(v)}
		},
	}
}
