package research

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

var jsonObject = regexp.MustCompile(`(?s)\{.*\}`)

func parsePlan(s string) (plan, error) {
	var p plan
	m := jsonObject.FindString(s)
	if m == "" {
		return p, errors.New("the model didn't return a research plan")
	}
	if err := json.Unmarshal([]byte(m), &p); err != nil {
		return p, fmt.Errorf("couldn't read the research plan: %w", err)
	}
	return p, nil
}
