package tools

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
)

func readRPCFromSSE(r io.Reader, id int64) (*rpcResponse, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 32<<20)
	var data strings.Builder
	want := strconv.FormatInt(id, 10)
	check := func() (*rpcResponse, bool) {
		if data.Len() == 0 {
			return nil, false
		}
		var rr rpcResponse
		raw := data.String()
		data.Reset()
		if json.Unmarshal([]byte(raw), &rr) == nil && strings.Trim(string(rr.ID), `"`) == want {
			return &rr, true
		}
		return nil, false
	}
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "data:") {
			data.WriteString(strings.TrimPrefix(line[5:], " "))
			continue
		}
		if line == "" {
			if rr, ok := check(); ok {
				return rr, nil
			}
		}
	}
	if rr, ok := check(); ok {
		return rr, nil
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return nil, errors.New("the server closed the stream without answering")
}
