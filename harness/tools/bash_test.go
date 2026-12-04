package tools

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestParseBashInput(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		timeout time.Duration
		valid   bool
	}{
		{"uses the default timeout when none is set", `{"command":"ls"}`, 30 * time.Second, true},
		{"uses the timeout the model sets", `{"command":"ls","timeout_s":600}`, 600 * time.Second, true},
		{"accepts a timeout sent as a numeric string", `{"command":"ls","timeout_s":"60"}`, 60 * time.Second, true},
		{"accepts a whole timeout written as a decimal", `{"command":"ls","timeout_s":"60.0"}`, 60 * time.Second, true},
		{"rejects a fractional timeout", `{"command":"ls","timeout_s":1.5}`, 0, false},
		{"rejects a timeout that is not a number", `{"command":"ls","timeout_s":"soon"}`, 0, false},
		{"rejects a timeout below one second", `{"command":"ls","timeout_s":0}`, 0, false},
		{"rejects a missing command", `{"timeout_s":5}`, 0, false},
		{"rejects malformed JSON", `{"command":`, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request, err := parseBashInput([]byte(c.input), 30*time.Second)
			if c.valid != (err == nil) {
				t.Fatalf("err = %v, valid = %v", err, c.valid)
			}
			if c.valid && request.timeout != c.timeout {
				t.Fatalf("timeout = %v, want %v", request.timeout, c.timeout)
			}
		})
	}
}

func TestTruncateMiddle(t *testing.T) {
	t.Run("keeps output at the limit", func(t *testing.T) {
		if got := truncateMiddle("abcdef", 6); got != "abcdef" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("truncates long output in the middle", func(t *testing.T) {
		got := truncateMiddle("head-"+strings.Repeat("x", 100)+"-tail", 10)
		if !strings.HasPrefix(got, "head-\n") || !strings.HasSuffix(got, "\n-tail") || !strings.Contains(got, "[... 100 bytes truncated ...]") {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("does not split a multi-byte character", func(t *testing.T) {
		got := truncateMiddle(strings.Repeat("é", 20), 9)
		if !utf8.ValidString(got) {
			t.Fatalf("invalid UTF-8: %q", got)
		}
	})
}

func TestFormatBashResult(t *testing.T) {
	cases := []struct {
		name    string
		run     bashRun
		spill   string
		isError bool
		want    string
	}{
		{"reports a zero exit as success", bashRun{output: []byte("ok"), exitCode: 0}, "", false, "exit code: 0\nok"},
		{"reports a non-zero exit as an error", bashRun{output: []byte("no"), exitCode: 2}, "", true, "exit code: 2"},
		{"reports a timeout as an error", bashRun{timedOut: true, exitCode: -1}, "", true, "timed out after 5s"},
		{"reports a start failure as an error", bashRun{err: errors.New("no bash")}, "", true, "no bash"},
		{"names the file holding the full output", bashRun{output: []byte("ok")}, ".dari/outputs/1.log", false, "[full output: .dari/outputs/1.log]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := formatBashResult(c.run, 5*time.Second, 100, c.spill)
			if result.IsError != c.isError || !strings.Contains(result.Content, c.want) {
				t.Fatalf("got %+v", result)
			}
		})
	}
}
