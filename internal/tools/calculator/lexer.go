package calculator

import (
	"strconv"
	"strings"
	"unicode"
)

type tokKind int

const (
	tokEOF tokKind = iota
	tokNum
	tokIdent
	tokOp
)

type token struct {
	kind tokKind
	text string
	num  float64
}

type calcParser struct {
	src string
	pos int
	tok token
}

func (p *calcParser) next() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
	if p.pos >= len(p.src) {
		p.tok = token{kind: tokEOF}
		return
	}
	c := p.src[p.pos]
	switch {
	case c >= '0' && c <= '9' || c == '.':
		p.number()
	case unicode.IsLetter(rune(c)):
		start := p.pos
		for p.pos < len(p.src) && (unicode.IsLetter(rune(p.src[p.pos])) || unicode.IsDigit(rune(p.src[p.pos]))) {
			p.pos++
		}
		p.tok = token{kind: tokIdent, text: strings.ToLower(p.src[start:p.pos])}
	default:
		p.pos++
		if c == '*' && p.pos < len(p.src) && p.src[p.pos] == '*' {
			p.pos++
			p.tok = token{kind: tokOp, text: "^"}
			return
		}
		p.tok = token{kind: tokOp, text: string(c)}
	}
}

// number reads a number token: digits with _ separators, a decimal
// point and an exponent.
func (p *calcParser) number() {
	start := p.pos
	for p.pos < len(p.src) && (isDigit(p.src[p.pos]) || p.src[p.pos] == '.' || p.src[p.pos] == '_') {
		p.pos++
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		q := p.pos + 1
		if q < len(p.src) && (p.src[q] == '+' || p.src[q] == '-') {
			q++
		}
		if q < len(p.src) && isDigit(p.src[q]) {
			p.pos = q
			for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
				p.pos++
			}
		}
	}
	text := strings.ReplaceAll(p.src[start:p.pos], "_", "")
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		p.tok = token{kind: tokOp, text: text}
		return
	}
	p.tok = token{kind: tokNum, num: v, text: text}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
