package calculator

import (
	"fmt"
	"strings"
)

// Evaluate computes an arithmetic expression: + - * / % ^, parentheses,
// constants (pi, e) and functions (sqrt, abs, ln, log, log2, exp, sin,
// cos, tan, asin, acos, atan, floor, ceil, round, min, max, pow).
func Evaluate(expr string) (float64, error) {
	p := &calcParser{src: strings.ReplaceAll(strings.ReplaceAll(expr, "×", "*"), "÷", "/")}
	p.next()
	v, err := p.expr()
	if err != nil {
		return 0, err
	}
	if p.tok.kind != tokEOF {
		return 0, fmt.Errorf("unexpected %q", p.tok.text)
	}
	return v, nil
}
