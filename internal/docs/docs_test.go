package docs

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func TestHTMLText(t *testing.T) {
	page := `<html><head><title>T</title><script>x()</script></head><body><nav>menu</nav>
<main><h1>Hello</h1><p>One <b>bold</b> word.</p><ul><li>a</li><li>b</li></ul><pre>code
  here</pre></main><footer>f</footer></body></html>`
	title, text := HTMLText([]byte(page))
	if title != "T" {
		t.Errorf("title %q", title)
	}
	for _, want := range []string{"# Hello", "One bold word.", "- a", "- b", "code\n  here"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %q", want, text)
		}
	}
	for _, bad := range []string{"menu", "x()", "f\n"} {
		if strings.Contains(text, bad) {
			t.Errorf("unexpected %q in %q", bad, text)
		}
	}
}

func TestExtractText(t *testing.T) {
	r, err := Extract("notes.md", []byte("# Title\nbody"))
	if err != nil || r.Kind != KindDocument || !strings.Contains(r.Text, "body") {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := Extract("blob.bin", []byte{0, 1, 2, 0xff}); err == nil {
		t.Fatal("binary should be unsupported")
	}
}

func TestXLSXText(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	sheet := func(v string) string {
		return `<worksheet><sheetData><row><c t="s"><v>` + v + `</v></c><c><v>7</v></c></row></sheetData></worksheet>`
	}
	for name, body := range map[string]string{
		"xl/sharedStrings.xml":      `<sst><si><t>first</t></si></sst>`,
		"xl/worksheets/sheet2.xml":  sheet("0"),
		"xl/worksheets/sheet10.xml": sheet("-1"), // a bad index must not panic
		"xl/worksheets/_rels/x.xml": "junk",
		"xl/worksheets/sheet1.xml":  sheet("0"),
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	text, err := xlsxText(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	want := "--- sheet 1 ---\nfirst,7\n--- sheet 2 ---\nfirst,7\n--- sheet 3 ---\n-1,7\n"
	if text != want {
		t.Fatalf("got %q, want %q", text, want)
	}
}
