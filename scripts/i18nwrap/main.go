// Command i18nwrap finds user-visible string literals in Go files and,
// with -w, wraps them in tr(...). It is a helper for translating the
// UI: review its report before writing. Generated GOX sidecars are
// report-only. Apply their suggested changes in the .gox sources.
//
//	go run ./scripts/i18nwrap internal/ui/*.go        # report
//	go run ./scripts/i18nwrap -w internal/ui/*.go     # rewrite
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var keyLike = regexp.MustCompile(`^[a-z0-9_.\-#:%/+*?=&|<>()\[\]{}@!,]*$`)

// visible reports whether s reads as text for people.
func visible(s string) bool {
	if strings.TrimSpace(s) == "" || !strings.ContainsFunc(s, func(r rune) bool { return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' }) {
		return false
	}
	if !strings.Contains(s, " ") && (keyLike.MatchString(s) || strings.Contains(s, "/") || strings.HasPrefix(s, "#") || strings.HasPrefix(s, "theme.")) {
		return false
	}
	if strings.HasPrefix(s, "http") || strings.HasPrefix(s, "%") && !strings.Contains(s, " ") {
		return false
	}
	return true
}

// skipCalls never take UI text.
var skipCalls = map[string]bool{
	"Errorf": true, "New": true, "Print": true, "Printf": true, "Println": true, "Fatal": true, "Fatalf": true,
	"HasPrefix": true, "HasSuffix": true, "Contains": true, "TrimPrefix": true, "TrimSuffix": true, "Split": true,
	"Index": true, "Replace": true, "ReplaceAll": true, "EqualFold": true, "Cut": true, "Join": true, "Fields": true,
	"tr": true, "trn": true, "Getenv": true, "MustCompile": true, "Complete": true, "Fprintf": true, "Fprintln": true,
	"WriteString": true, "Fprint": true, "Debug": true, "Info": true, "Warn": true, "Error": true,
}

type hit struct {
	pos, end int
	line     int
	text     string
	note     string
}

func main() {
	write := flag.Bool("w", false, "rewrite files")
	flag.Parse()
	total := 0
	for _, path := range flag.Args() {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		n, err := process(path, *write)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		total += n
	}
	fmt.Fprintln(os.Stderr, total, "strings")
}

// process reports the visible strings of the file at path, wrapping
// them when write is set, and returns how many it found.
func process(path string, write bool) (int, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	hits, err := findHits(path, src)
	if err != nil {
		return 0, err
	}
	for _, h := range hits {
		fmt.Printf("%s:%d\t%q", path, h.line, h.text)
		if h.note != "" {
			fmt.Printf("\t[%s]", h.note)
		}
		fmt.Println()
	}
	if !write || len(hits) == 0 || strings.HasSuffix(path, "_gox.go") {
		return len(hits), nil
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].pos > hits[j].pos })
	out := src
	for _, h := range hits {
		if h.note != "" {
			continue
		}
		out = append(out[:h.pos:h.pos], append([]byte("tr("+string(src[h.pos:h.end])+")"), out[h.end:]...)...)
	}
	// The file exists, so WriteFile keeps its mode; 0o644 suits source.
	return len(hits), os.WriteFile(path, out, 0o644) //nolint:gosec // G306: rewriting a source file, not private data
}

// findHits lists the string literals in src that read as UI text.
func findHits(path string, src []byte) ([]hit, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var hits []hit
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil || !visible(s) {
			return true
		}
		note, skip := literalContext(stack)
		if !skip {
			hits = append(hits, hit{pos: fset.Position(lit.Pos()).Offset, end: fset.Position(lit.End()).Offset, line: fset.Position(lit.Pos()).Line, text: s, note: note})
		}
		return true
	})
	return hits, nil
}

// literalContext looks at the nodes enclosing the literal ending stack: skip
// is set where it can't be UI text (imports, struct tags, case labels,
// comparisons, arguments to skipCalls), and note marks package-level
// declarations, which tr() can't wrap.
func literalContext(stack []ast.Node) (note string, skip bool) {
	for i := len(stack) - 2; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.ImportSpec, *ast.Field:
			return "", true
		case *ast.CaseClause:
			for _, e := range p.List {
				if e == stack[i+1] {
					return "", true
				}
			}
			return note, false
		case *ast.BinaryExpr:
			if p.Op == token.EQL || p.Op == token.NEQ {
				return "", true
			}
		case *ast.CallExpr:
			if skipCalls[callName(p)] && i == len(stack)-2 {
				return "", true
			}
		case *ast.GenDecl:
			if p.Tok == token.CONST || p.Tok == token.VAR {
				note = "package-level " + p.Tok.String()
			}
		case *ast.FuncDecl:
			return note, false
		}
	}
	return note, false
}

func callName(c *ast.CallExpr) string {
	switch fn := c.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}
