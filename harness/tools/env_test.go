package tools

import (
	"slices"
	"testing"
)

func TestScrubEnv(t *testing.T) {
	environ := []string{"PATH=/bin", "ALPACA_API_KEY_ID=key", "ANTHROPIC_API_KEY=ollama", "HOME=/home/a", "MY_ALPACA_NOTE=x"}
	got := scrubEnv(environ)
	want := []string{"PATH=/bin", "HOME=/home/a", "MY_ALPACA_NOTE=x"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestContainsPath(t *testing.T) {
	cases := []struct {
		name   string
		parent string
		child  string
		want   bool
	}{
		{"contains itself", "/code/dari", "/code/dari", true},
		{"contains a nested directory", "/code", "/code/dari", true},
		{"does not contain a sibling", "/code/dari-workspace", "/code/dari", false},
		{"does not contain its parent", "/code/dari/work", "/code/dari", false},
		{"does not contain a sibling with a dotted name", "/code/a", "/code/..b", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := containsPath(c.parent, c.child); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}
