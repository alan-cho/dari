package market

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestFeedHistoryEnd(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	cases := []struct {
		name    string
		feed    Feed
		wantEnd time.Time
	}{
		{"clamps iex history to the SIP delay", IEXFeed, now.Add(-sipDelay)},
		{"clamps test history to the SIP delay", TestFeed, now.Add(-sipDelay)},
		{"reads sip history up to now", SIPFeed, now},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){"GET /v2/stocks/bars": fixed(200, `{"bars":{},"next_page_token":null}`)})
			alpaca.feed = c.feed
			if _, err := alpaca.Bars(t.Context(), BarsRequest{Symbol: "AAPL", Timeframe: Minute, Start: now.Add(-time.Hour), End: now}); err != nil {
				t.Fatal(err)
			}
			query, _ := url.ParseQuery((*calls)[0].query)
			end, _ := time.Parse(time.RFC3339, query.Get("end"))
			if query.Get("feed") != "sip" || end.Sub(c.wantEnd).Abs() > 2*time.Second {
				t.Fatalf("feed = %s, end = %v, want %v", query.Get("feed"), end, c.wantEnd)
			}
		})
	}
}

func TestAlpacaQuoteFollowsTheFeed(t *testing.T) {
	cases := map[Feed]string{IEXFeed: "feed=iex", TestFeed: "feed=iex", SIPFeed: "feed=sip"}
	for feed, want := range cases {
		alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){
			"GET /v2/stocks/quotes/latest": fixed(200, `{"quotes":{"AAPL":{"t":"2026-06-01T14:30:00Z","ap":101.2,"bp":101.1}}}`),
		})
		alpaca.feed = feed
		if _, err := alpaca.Quote(t.Context(), "AAPL"); err != nil || !strings.Contains((*calls)[0].query, want) {
			t.Fatalf("%s: query = %s, err = %v", feed, (*calls)[0].query, err)
		}
	}
}

func TestAlpacaIEXMinutes(t *testing.T) {
	alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){"GET /v2/stocks/bars": pagedBars})
	start := time.Date(2024, 1, 2, 15, 0, 0, 0, time.UTC)
	bars, err := alpaca.IEXMinutes(t.Context(), "AAPL", start, start.Add(time.Hour))
	if err != nil || len(bars) != 3 {
		t.Fatalf("bars = %+v, err = %v", bars, err)
	}
	for _, want := range []string{"feed=iex", "timeframe=1Min"} {
		if !strings.Contains((*calls)[0].query, want) {
			t.Fatalf("query %q is missing %q", (*calls)[0].query, want)
		}
	}
}

func TestFeedSettings(t *testing.T) {
	now := time.Date(2026, 12, 8, 15, 30, 45, 0, time.UTC)
	if seam, ok := IEXFeed.Seam(now); !ok || !seam.Equal(time.Date(2026, 12, 8, 15, 14, 0, 0, time.UTC)) {
		t.Fatalf("iex seam = %v, %v", seam, ok)
	}
	if _, ok := SIPFeed.Seam(now); ok {
		t.Fatal("sip has no seam")
	}
	if SIPFeed.StreamURL() != "wss://stream.data.alpaca.markets/v2/sip" || TestFeed.StreamURL() != "wss://stream.data.alpaca.markets/v2/test" {
		t.Fatalf("stream URLs = %s, %s", SIPFeed.StreamURL(), TestFeed.StreamURL())
	}
	if SIPFeed.SymbolLimit() != 0 || IEXFeed.SymbolLimit() != 30 {
		t.Fatal("only sip is unlimited")
	}
	if _, err := ParseFeed("delayed_sip"); err == nil {
		t.Fatal("an unknown feed must be rejected")
	}
}
