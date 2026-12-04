package config

import (
	"slices"
	"testing"

	herrors "dari/harness/errors"
)

func TestParseList(t *testing.T) {
	allowed := []string{"bash", "python"}
	cases := []struct {
		name  string
		value string
		want  []string
		valid bool
	}{
		{"returns none for an empty value", "", nil, true},
		{"trims spaces and skips empty entries", " bash , ,python", []string{"bash", "python"}, true},
		{"collapses duplicates", "bash,bash", []string{"bash"}, true},
		{"rejects a name outside the allowed list", "bash,curl", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseList("TOOLS", c.value, allowed)
			if !c.valid {
				if !herrors.HasCode(err, herrors.InvalidEnv) {
					t.Fatalf("expected %s, got %v", herrors.InvalidEnv, err)
				}
				return
			}
			if err != nil || !slices.Equal(got, c.want) {
				t.Fatalf("got %v, %v; want %v", got, err, c.want)
			}
		})
	}
}
