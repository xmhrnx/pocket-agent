package office

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var sheetNum = regexp.MustCompile(`^xl/worksheets/sheet(\d+)\.xml$`)

func SpreadsheetText(data []byte) (string, error) {
	z, err := openZip(data)
	if err != nil {
		return "", fmt.Errorf("can't read the spreadsheet: %w", err)
	}
	var shared []string
	if part, err := readZipFile(z, "xl/sharedStrings.xml"); err == nil {
		var sst struct {
			SI []struct {
				T string `xml:"t"`
				R []struct {
					T string `xml:"t"`
				} `xml:"r"`
			} `xml:"si"`
		}
		if xml.Unmarshal(part, &sst) == nil {
			for _, si := range sst.SI {
				var s strings.Builder
				s.WriteString(si.T)
				for _, r := range si.R {
					s.WriteString(r.T)
				}
				shared = append(shared, s.String())
			}
		}
	}
	// Sheets in number order: sheet10 after sheet9.
	type sheet struct {
		n    int
		name string
	}
	var sheets []sheet
	for _, f := range z.File {
		if m := sheetNum.FindStringSubmatch(f.Name); m != nil {
			n, _ := strconv.Atoi(m[1])
			sheets = append(sheets, sheet{n, f.Name})
		}
	}
	sort.Slice(sheets, func(i, j int) bool { return sheets[i].n < sheets[j].n })
	var b strings.Builder
	for i, sh := range sheets {
		part, err := readZipFile(z, sh.name)
		if err != nil {
			continue
		}
		var ws struct {
			Rows []struct {
				C []struct {
					T  string `xml:"t,attr"`
					V  string `xml:"v"`
					IS struct {
						T string `xml:"t"`
					} `xml:"is"`
				} `xml:"c"`
			} `xml:"sheetData>row"`
		}
		if xml.Unmarshal(part, &ws) != nil {
			continue
		}
		fmt.Fprintf(&b, "--- sheet %d ---\n", i+1)
		for _, row := range ws.Rows {
			cells := make([]string, 0, len(row.C))
			for _, c := range row.C {
				v := c.V
				switch c.T {
				case "s":
					if idx, err := strconv.Atoi(c.V); err == nil && idx >= 0 && idx < len(shared) {
						v = shared[idx]
					}
				case "inlineStr":
					v = c.IS.T
				}
				cells = append(cells, v)
			}
			b.WriteString(strings.Join(cells, ","))
			b.WriteByte('\n')
		}
	}
	return b.String(), nil
}
