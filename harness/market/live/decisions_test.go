package live

import (
	"slices"
	"testing"
	"time"
)

func TestParseMessages(t *testing.T) {
	data := `[
		{"T":"success","msg":"authenticated"},
		{"T":"t","S":"AAPL","p":231.5,"s":10,"t":"2026-12-08T15:00:00.5Z","c":["@"]},
		{"T":"b","S":"AAPL","o":1,"h":2,"l":0.5,"c":1.5,"v":9,"t":"2026-12-08T15:00:00Z"},
		{"T":"u","S":"AAPL","o":1,"h":3,"l":0.5,"c":2.5,"v":12,"t":"2026-12-08T15:00:00Z"},
		{"T":"q","S":"AAPL","bp":231.4,"ap":231.6},
		{"T":"subscription","trades":["AAPL"],"bars":["AAPL"]},
		{"T":"error","code":406,"msg":"connection limit exceeded"}
	]`
	messages, err := parseMessages([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	kinds := make([]messageKind, len(messages))
	for index, parsed := range messages {
		kinds[index] = parsed.kind
	}
	if want := []messageKind{successMessage, tradeMessage, barMessage, barMessage, subscriptionMessage, errorMessage}; !slices.Equal(kinds, want) {
		t.Fatalf("kinds = %v, want %v", kinds, want)
	}
	trade, updated, failure := messages[1].trade, messages[3].bar, messages[5]
	if trade.Price != 231.5 || trade.Time.Nanosecond() != 5e8 || updated.High != 3 || updated.Volume != 12 || failure.code != 406 {
		t.Fatalf("trade = %+v, updated = %+v, error = %+v", trade, updated, failure)
	}
	if _, err := parseMessages([]byte(`{"T":"t"}`)); err == nil {
		t.Fatal("a message that is not an array must be an error")
	}
}

func TestSubscriptionChanges(t *testing.T) {
	subscribe, unsubscribe := subscriptionChanges([]string{"AAPL", "MSFT"}, []string{"MSFT", "TSLA"})
	if !slices.Equal(subscribe, []string{"TSLA"}) || !slices.Equal(unsubscribe, []string{"AAPL"}) {
		t.Fatalf("subscribe = %v, unsubscribe = %v", subscribe, unsubscribe)
	}
	subscribe, unsubscribe = subscriptionChanges([]string{"AAPL"}, []string{"AAPL"})
	if subscribe != nil || unsubscribe != nil {
		t.Fatalf("an unchanged set must send nothing, got %v and %v", subscribe, unsubscribe)
	}
}

func TestBackoff(t *testing.T) {
	cases := []struct {
		name    string
		attempt int
		code    int
		want    time.Duration
	}{
		{"starts at one unit", 0, 0, time.Second},
		{"doubles each attempt", 3, 0, 8 * time.Second},
		{"caps at thirty units", 5, 0, 30 * time.Second},
		{"stays capped on later attempts", 40, 0, 30 * time.Second},
		{"waits at least a minute after a connection limit", 0, codeConnectionLimit, time.Minute},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := backoff(c.attempt, c.code, time.Second); got != c.want {
				t.Fatalf("backoff = %v, want %v", got, c.want)
			}
		})
	}
}

func TestWantedSymbols(t *testing.T) {
	cases := []struct {
		name      string
		listeners [][]string
		limit     int
		want      []string
	}{
		{"unions the listeners in order", [][]string{{"AAPL", "MSFT"}, {"MSFT", "TSLA"}}, 30, []string{"AAPL", "MSFT", "TSLA"}},
		{"caps at the feed limit", [][]string{{"AAPL", "MSFT"}, {"TSLA"}}, 2, []string{"AAPL", "MSFT"}},
		{"has no cap when the limit is zero", [][]string{{"AAPL"}, {"MSFT"}, {"TSLA"}}, 0, []string{"AAPL", "MSFT", "TSLA"}},
		{"is empty without listeners", nil, 30, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := wantedSymbols(c.listeners, c.limit); !slices.Equal(got, c.want) {
				t.Fatalf("wanted = %v, want %v", got, c.want)
			}
		})
	}
}

func TestStateForCode(t *testing.T) {
	cases := map[int]State{codeConnectionLimit: Limited, codeSymbolLimit: SymbolLimit, codeInsufficientAccess: Unsubscribed, 402: Reconnecting, 0: Reconnecting}
	for code, want := range cases {
		if got := stateForCode(code); got != want {
			t.Fatalf("stateForCode(%d) = %s, want %s", code, got, want)
		}
	}
}
