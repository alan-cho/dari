package agent

import (
	"encoding/json"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func TestThinkingParamOnTheWire(t *testing.T) {
	cases := []struct {
		name     string
		thinking Thinking
		want     string
	}{
		{"turns thinking on as adaptive", ThinkingOn, `{"type":"adaptive"}`},
		{"turns thinking off as disabled", ThinkingOff, `{"type":"disabled"}`},
		{"sends nothing for auto", ThinkingAuto, ""},
		{"sends nothing for settings built without a merge", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			encoded, err := json.Marshal(anthropic.MessageNewParams{Model: "m", MaxTokens: 1, Thinking: thinkingParam(c.thinking)})
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			if got := string(fields["thinking"]); got != c.want {
				t.Fatalf("thinking = %s, want %q", got, c.want)
			}
		})
	}
}
