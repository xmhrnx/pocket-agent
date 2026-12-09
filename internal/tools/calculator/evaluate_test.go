package calculator

import "testing"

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
