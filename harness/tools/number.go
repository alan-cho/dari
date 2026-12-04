package tools

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type number float64

func (n *number) UnmarshalJSON(data []byte) error {
	var parsed float64
	if err := json.Unmarshal(data, &parsed); err == nil {
		*n = number(parsed)
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("%s is not a number", data)
	}
	parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return fmt.Errorf("%q is not a number", text)
	}
	*n = number(parsed)
	return nil
}

func (n number) whole() (int64, bool) {
	value := float64(n)
	if value != math.Trunc(value) || math.Abs(value) > math.MaxInt32 {
		return 0, false
	}
	return int64(value), true
}
