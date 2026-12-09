package calculator

import (
	"errors"
	"fmt"
	"math"
)

func callFunc(name string, a []float64) (float64, error) {
	one := map[string]func(float64) float64{
		"sqrt": math.Sqrt, "abs": math.Abs, "ln": math.Log, "log": math.Log10, "log10": math.Log10,
		"log2": math.Log2, "exp": math.Exp, "sin": math.Sin, "cos": math.Cos, "tan": math.Tan,
		"asin": math.Asin, "acos": math.Acos, "atan": math.Atan, "floor": math.Floor,
		"ceil": math.Ceil, "round": math.Round, "cbrt": math.Cbrt, "trunc": math.Trunc,
	}
	if f, ok := one[name]; ok {
		if len(a) != 1 {
			return 0, fmt.Errorf("%s takes one argument", name)
		}
		return f(a[0]), nil
	}
	switch name {
	case "pow":
		if len(a) != 2 {
			return 0, errors.New("pow takes two arguments")
		}
		return math.Pow(a[0], a[1]), nil
	case "min", "max":
		if len(a) == 0 {
			return 0, fmt.Errorf("%s needs arguments", name)
		}
		v := a[0]
		for _, x := range a[1:] {
			if name == "min" {
				v = math.Min(v, x)
			} else {
				v = math.Max(v, x)
			}
		}
		return v, nil
	}
	return 0, fmt.Errorf("unknown function %s()", name)
}
