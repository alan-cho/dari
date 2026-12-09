package live

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const waitLimit = 2 * time.Second

type fakeStream struct {
	connects   atomic.Int32
	open       atomic.Int32
	authReply  string
	requests   chan subscriptionRequest
	send       chan string
	disconnect chan struct{}
}

func startStream(t *testing.T, authReply string) (*fakeStream, string) {
	stream := &fakeStream{authReply: authReply, requests: make(chan subscriptionRequest, 64), send: make(chan string, 64), disconnect: make(chan struct{}, 1)}
	server := httptest.NewServer(http.HandlerFunc(stream.serve))
	t.Cleanup(server.Close)
	return stream, "ws" + strings.TrimPrefix(server.URL, "http")
}

func (f *fakeStream) serve(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	f.connects.Add(1)
	f.open.Add(1)
	defer f.open.Add(-1)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	conn.Write(ctx, websocket.MessageText, []byte(`[{"T":"success","msg":"connected"}]`))
	var auth authRequest
	if wsjson.Read(ctx, conn, &auth) != nil || auth.Key != "key" {
		return
	}
	conn.Write(ctx, websocket.MessageText, []byte(f.authReply))
	go f.answerSubscriptions(ctx, cancel, conn)
	for {
		select {
		case payload := <-f.send:
			conn.Write(ctx, websocket.MessageText, []byte(payload))
		case <-f.disconnect:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (f *fakeStream) answerSubscriptions(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn) {
	defer cancel()
	for {
		var request subscriptionRequest
		if wsjson.Read(ctx, conn, &request) != nil {
			return
		}
		f.requests <- request
		conn.Write(ctx, websocket.MessageText, []byte(`[{"T":"subscription","trades":[],"bars":[]}]`))
	}
}

const authenticated = `[{"T":"success","msg":"authenticated"}]`

func testHub(url string, buffer int) *Hub {
	return NewHub(Config{URL: url, KeyID: "key", Secret: "secret", SymbolLimit: 30, IdleTimeout: 50 * time.Millisecond, BackoffUnit: time.Millisecond, Buffer: buffer})
}

func nextRequest(t *testing.T, stream *fakeStream) subscriptionRequest {
	t.Helper()
	select {
	case request := <-stream.requests:
		return request
	case <-time.After(waitLimit):
		t.Fatal("no subscription request arrived")
		return subscriptionRequest{}
	}
}

func nextUpdate(t *testing.T, updates <-chan Update, event EventName) Update {
	t.Helper()
	deadline := time.After(waitLimit)
	for {
		select {
		case update, ok := <-updates:
			if !ok {
				t.Fatalf("updates closed while waiting for %s", event)
			}
			if update.Event == event {
				return update
			}
		case <-deadline:
			t.Fatalf("no %s update arrived", event)
		}
	}
}

func nextState(t *testing.T, updates <-chan Update, state State) {
	t.Helper()
	deadline := time.After(waitLimit)
	for {
		update := nextUpdate(t, updates, StatusEvent)
		if update.Data.(Status).State == state {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("status never reached %s", state)
		default:
		}
	}
}

func eventually(t *testing.T, condition func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestHubConnectsOnlyWhileListening(t *testing.T) {
	stream, url := startStream(t, authenticated)
	hub := testHub(url, 16)
	time.Sleep(20 * time.Millisecond)
	if stream.connects.Load() != 0 {
		t.Fatal("the hub connected before anyone listened")
	}
	updates, stop := hub.Listen([]string{"AAPL"})
	if request := nextRequest(t, stream); request.Action != "subscribe" || !slices.Equal(request.Trades, []string{"AAPL"}) || !slices.Equal(request.UpdatedBars, []string{"AAPL"}) {
		t.Fatalf("request = %+v", request)
	}
	nextState(t, updates, Live)
	stop()
	eventually(t, func() bool { return stream.open.Load() == 0 }, "the idle hub to disconnect")
	updates, stop = hub.Listen([]string{"AAPL"})
	defer stop()
	nextState(t, updates, Live)
	if stream.connects.Load() != 2 {
		t.Fatalf("connects = %d", stream.connects.Load())
	}
}

func TestHubResubscribesAsListenersChange(t *testing.T) {
	stream, url := startStream(t, authenticated)
	hub := testHub(url, 16)
	_, stopApple := hub.Listen([]string{"AAPL"})
	nextRequest(t, stream)
	_, stopMicrosoft := hub.Listen([]string{"AAPL", "MSFT"})
	defer stopMicrosoft()
	if request := nextRequest(t, stream); request.Action != "subscribe" || !slices.Equal(request.Trades, []string{"MSFT"}) {
		t.Fatalf("request = %+v", request)
	}
	_, stopTesla := hub.Listen([]string{"TSLA"})
	nextRequest(t, stream)
	stopTesla()
	if request := nextRequest(t, stream); request.Action != "unsubscribe" || !slices.Equal(request.Bars, []string{"TSLA"}) {
		t.Fatalf("request = %+v", request)
	}
	stopApple()
	select {
	case request := <-stream.requests:
		t.Fatalf("AAPL is still wanted by another listener, got %+v", request)
	case <-time.After(20 * time.Millisecond):
	}
}

func TestHubSendsEachListenerOnlyItsSymbols(t *testing.T) {
	stream, url := startStream(t, authenticated)
	hub := testHub(url, 16)
	apple, stopApple := hub.Listen([]string{"AAPL"})
	defer stopApple()
	microsoft, stopMicrosoft := hub.Listen([]string{"MSFT"})
	defer stopMicrosoft()
	nextState(t, apple, Live)
	nextState(t, microsoft, Live)
	stream.send <- `[{"T":"t","S":"AAPL","p":231.5,"s":10,"t":"2026-12-08T15:00:00.5Z"},{"T":"b","S":"MSFT","o":1,"h":2,"l":0.5,"c":1.5,"v":9,"t":"2026-12-08T15:00:00Z"}]`
	trade := nextUpdate(t, apple, TradeEvent).Data.(Trade)
	bar := nextUpdate(t, microsoft, BarEvent).Data.(MinuteBar)
	if trade.Symbol != "AAPL" || trade.Price != 231.5 || bar.Symbol != "MSFT" || bar.Close != 1.5 {
		t.Fatalf("trade = %+v, bar = %+v", trade, bar)
	}
	select {
	case update := <-apple:
		t.Fatalf("AAPL listener got %+v", update)
	case <-time.After(20 * time.Millisecond):
	}
	late, stopLate := hub.Listen([]string{"AAPL"})
	defer stopLate()
	if snapshot := nextUpdate(t, late, TradeEvent).Data.(Trade); snapshot.Price != 231.5 {
		t.Fatalf("a new listener must get the last trade, got %+v", snapshot)
	}
}

func TestHubDropsASlowListener(t *testing.T) {
	stream, url := startStream(t, authenticated)
	hub := testHub(url, 4)
	stuck, stopStuck := hub.Listen([]string{"AAPL"})
	defer stopStuck()
	reader, stopReader := hub.Listen([]string{"AAPL"})
	defer stopReader()
	nextState(t, reader, Live)
	for range 8 {
		stream.send <- `[{"T":"t","S":"AAPL","p":1,"s":1,"t":"2026-12-08T15:00:00Z"}]`
		nextUpdate(t, reader, TradeEvent)
	}
	eventually(t, func() bool {
		for {
			select {
			case _, ok := <-stuck:
				if !ok {
					return true
				}
			default:
				return false
			}
		}
	}, "the slow listener to be closed")
}

func TestHubReconnectsAfterTheStreamDrops(t *testing.T) {
	stream, url := startStream(t, authenticated)
	hub := testHub(url, 16)
	updates, stop := hub.Listen([]string{"AAPL"})
	defer stop()
	nextState(t, updates, Live)
	nextRequest(t, stream)
	stream.disconnect <- struct{}{}
	nextState(t, updates, Reconnecting)
	nextState(t, updates, Live)
	if request := nextRequest(t, stream); !slices.Equal(request.Trades, []string{"AAPL"}) || stream.connects.Load() != 2 {
		t.Fatalf("request = %+v, connects = %d", request, stream.connects.Load())
	}
}

func TestHubReportsAConnectionLimit(t *testing.T) {
	_, url := startStream(t, `[{"T":"error","code":406,"msg":"connection limit exceeded"}]`)
	hub := testHub(url, 16)
	updates, stop := hub.Listen([]string{"AAPL"})
	defer stop()
	nextState(t, updates, Limited)
}
