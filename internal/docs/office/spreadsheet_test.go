package office

import (
	"archive/zip"
	"bytes"
	"testing"
)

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
	text, err := SpreadsheetText(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	want := "--- sheet 1 ---\nfirst,7\n--- sheet 2 ---\nfirst,7\n--- sheet 3 ---\n-1,7\n"
	if text != want {
		t.Fatalf("got %q, want %q", text, want)
	}
}
