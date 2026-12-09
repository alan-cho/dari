package server

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dari/harness/agent"
	"dari/harness/market/live"
	"dari/harness/tools"
)

type fakeStream struct {
	symbols []string
	updates chan live.Update
	stopped atomic.Bool
}

func (f *fakeStream) Listen(symbols []string) (<-chan live.Update, func()) {
	f.symbols = symbols
	return f.updates, func() { f.stopped.Store(true) }
}

func TestParseStreamSymbols(t *testing.T) {
	many := strings.Repeat("A,", 30) + strings.Join([]string{"B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "AA", "AB", "AC", "AD", "AE"}, ",")
	cases := []struct {
		name  string
		raw   string
		want  []string
		valid bool
	}{
		{"normalizes and dedupes symbols", " aapl,MSFT,,aapl ", []string{"AAPL", "MSFT"}, true},
		{"accepts thirty symbols", strings.Join([]string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "AA", "AB", "AC", "AD"}, ","), nil, true},
		{"rejects thirty-one symbols", many, nil, false},
		{"rejects an empty list", " , ", nil, false},
		{"rejects a malformed symbol", "AAPL,../x", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseStreamSymbols(c.raw)
			if (err == nil) != c.valid || (c.want != nil && !slices.Equal(got, c.want)) {
				t.Fatalf("symbols = %v, err = %v", got, err)
			}
		})
	}
}

func TestFormatEvent(t *testing.T) {
	trade := live.Update{Event: live.TradeEvent, Data: live.Trade{Symbol: "AAPL", Time: time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC), Price: 231.5, Size: 10}}
	event, err := formatEvent(trade, 0)
	if want := "event: trade\ndata: {\"symbol\":\"AAPL\",\"time\":\"2026-12-08T15:00:00Z\",\"price\":231.5,\"size\":10}\n\n"; err != nil || string(event) != want {
		t.Fatalf("event = %q, err = %v", event, err)
	}
	fatal, _ := formatEvent(live.Update{Event: live.StatusEvent, Data: live.Status{State: noBrokerState}}, time.Minute)
	if string(fatal) != "event: status\nretry: 60000\ndata: {\"state\":\"no_broker\"}\n\n" {
		t.Fatalf("fatal = %q", fatal)
	}
}

func openStream(t *testing.T, reads Reads, query string) (*bufio.Reader, *http.Response, context.CancelFunc) {
	server := httptest.NewServer(NewHandler(agent.NewClient(tools.Startup{}), reads))
	t.Cleanup(server.Close)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/market/stream?symbols="+query, nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	return bufio.NewReader(response.Body), response, cancel
}

func readEvent(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	var event strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("stream ended after %q: %v", event.String(), err)
		}
		if line == "\n" {
			return event.String()
		}
		event.WriteString(line)
	}
}

func readUntil(t *testing.T, reader *bufio.Reader, prefix string) string {
	t.Helper()
	for {
		if event := readEvent(t, reader); strings.HasPrefix(event, prefix) {
			return event
		}
	}
}

func TestStreamRouteReportsProblemsAsEvents(t *testing.T) {
	cases := []struct {
		name  string
		reads Reads
		query string
		state live.State
	}{
		{"without a broker", Reads{}, "AAPL", noBrokerState},
		{"for a malformed symbol", Reads{Stream: &fakeStream{}}, "AAPL,../x", badSymbolsState},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reader, response, _ := openStream(t, c.reads, c.query)
			if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/event-stream" {
				t.Fatalf("status = %d, type = %s", response.StatusCode, response.Header.Get("Content-Type"))
			}
			if event := readEvent(t, reader); !strings.Contains(event, `"state":"`+string(c.state)+`"`) || !strings.Contains(event, "retry: 60000") {
				t.Fatalf("event = %q", event)
			}
		})
	}
}

func TestStreamRouteRelaysUpdatesUntilTheClientLeaves(t *testing.T) {
	stream := &fakeStream{updates: make(chan live.Update, 4)}
	reader, _, cancel := openStream(t, Reads{Stream: stream, Heartbeat: 10 * time.Millisecond}, "aapl")
	stream.updates <- live.Update{Event: live.TradeEvent, Data: live.Trade{Symbol: "AAPL", Price: 1}}
	if event := readUntil(t, reader, "event:"); !strings.HasPrefix(event, "event: trade\n") || !slices.Equal(stream.symbols, []string{"AAPL"}) {
		t.Fatalf("event = %q, symbols = %v", event, stream.symbols)
	}
	readUntil(t, reader, ": heartbeat")
	cancel()
	eventually(t, stream.stopped.Load, "the route to stop listening")
}

func TestStreamRouteEndsWhenTheHubDropsASlowClient(t *testing.T) {
	stream := &fakeStream{updates: make(chan live.Update)}
	reader, _, _ := openStream(t, Reads{Stream: stream, Heartbeat: time.Hour}, "AAPL")
	close(stream.updates)
	if event := readEvent(t, reader); !strings.Contains(event, `"state":"slow"`) {
		t.Fatalf("event = %q", event)
	}
	if _, err := reader.ReadString('\n'); err == nil {
		t.Fatal("the stream must end after a slow status")
	}
}

func eventually(t *testing.T, condition func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}
