package calculator

import (
	"errors"
	"fmt"
	"math"
)

func (p *calcParser) expr() (float64, error) {
	v, err := p.term()
	if err != nil {
		return 0, err
	}
	for p.tok.kind == tokOp && (p.tok.text == "+" || p.tok.text == "-") {
		op := p.tok.text
		p.next()
		r, err := p.term()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			v += r
		} else {
			v -= r
		}
	}
	return v, nil
}

func (p *calcParser) term() (float64, error) {
	v, err := p.unary()
	if err != nil {
		return 0, err
	}
	for p.tok.kind == tokOp && (p.tok.text == "*" || p.tok.text == "/" || p.tok.text == "%") {
		op := p.tok.text
		p.next()
		r, err := p.unary()
		if err != nil {
			return 0, err
		}
		switch op {
		case "*":
			v *= r
		case "/":
			if r == 0 {
				return 0, errors.New("division by zero")
			}
			v /= r
		case "%":
			v = math.Mod(v, r)
		}
	}
	return v, nil
}

func (p *calcParser) unary() (float64, error) {
	if p.tok.kind == tokOp && (p.tok.text == "-" || p.tok.text == "+") {
		neg := p.tok.text == "-"
		p.next()
		v, err := p.unary()
		if neg {
			v = -v
		}
		return v, err
	}
	return p.power()
}

func (p *calcParser) power() (float64, error) {
	base, err := p.postfix()
	if err != nil {
		return 0, err
	}
	if p.tok.kind == tokOp && p.tok.text == "^" {
		p.next()
		exp, err := p.unary() // right associative
		if err != nil {
			return 0, err
		}
		return math.Pow(base, exp), nil
	}
	return base, nil
}

func (p *calcParser) postfix() (float64, error) {
	v, err := p.primary()
	if err != nil {
		return 0, err
	}
	for p.tok.kind == tokOp && p.tok.text == "!" {
		p.next()
		if v < 0 || v != math.Trunc(v) || v > 170 {
			return 0, errors.New("factorial needs a whole number from 0 to 170")
		}
		r := 1.0
		for i := 2.0; i <= v; i++ {
			r *= i
		}
		v = r
	}
	return v, nil
}

func (p *calcParser) primary() (float64, error) {
	switch p.tok.kind {
	case tokNum:
		v := p.tok.num
		p.next()
		return v, nil
	case tokOp:
		if p.tok.text == "(" {
			p.next()
			v, err := p.expr()
			if err != nil {
				return 0, err
			}
			if p.tok.text != ")" {
				return 0, errors.New("missing )")
			}
			p.next()
			return v, nil
		}
	case tokEOF:
		return 0, errors.New("unexpected end of expression")
	case tokIdent:
		name := p.tok.text
		p.next()
		switch name {
		case "pi":
			return math.Pi, nil
		case "e":
			return math.E, nil
		case "tau":
			return 2 * math.Pi, nil
		}
		if p.tok.text != "(" {
			return 0, fmt.Errorf("unknown name %q", name)
		}
		p.next()
		var args []float64
		for p.tok.text != ")" {
			v, err := p.expr()
			if err != nil {
				return 0, err
			}
			args = append(args, v)
			if p.tok.text == "," {
				p.next()
				continue
			}
			if p.tok.text != ")" {
				return 0, fmt.Errorf("expected , or ) in %s()", name)
			}
		}
		p.next()
		return callFunc(name, args)
	}
	return 0, fmt.Errorf("unexpected %q", p.tok.text)
}
