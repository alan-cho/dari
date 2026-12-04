package config

import (
	"testing"

	herrors "dari/harness/errors"
)

func TestMovedError(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		code herrors.Code
	}{
		{"passes an env with only startup variables", map[string]string{"SERVER_URL": "http://x", "ALPACA_API_KEY_ID": "k"}, ""},
		{"ignores a moved variable that is set but empty", map[string]string{"TOOLS": ""}, ""},
		{"fails on a moved variable", map[string]string{"TOOLS": "bash"}, herrors.InvalidEnv},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := movedError(func(name string) (string, bool) { value, ok := c.env[name]; return value, ok })
			if (c.code == "") != (err == nil) || (c.code != "" && !herrors.HasCode(err, c.code)) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}
