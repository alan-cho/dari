package live

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	streamReadLimit    = 1 << 20
	authenticatedReply = "authenticated"
)

type EventName string

const (
	TradeEvent  EventName = "trade"
	BarEvent    EventName = "bar"
	StatusEvent EventName = "status"
)

type Update struct {
	Event EventName
	Data  any
}

type Status struct {
	State   State  `json:"state"`
	Message string `json:"message,omitempty"`
}

type Config struct {
	URL         string
	KeyID       string
	Secret      string
	SymbolLimit int
	IdleTimeout time.Duration
	BackoffUnit time.Duration
	Buffer      int
}

type listener struct {
	symbols []string
	updates chan Update
}

type Hub struct {
	config    Config
	mutex     sync.Mutex
	listeners []*listener
	trades    map[string]Trade
	status    Status
	running   bool
	changed   chan struct{}
}

type streamError struct {
	code    int
	message string
}

func (e *streamError) Error() string {
	return fmt.Sprintf("alpaca stream error %d: %s", e.code, e.message)
}

type readResult struct {
	messages []message
	err      error
}

var errIdle = errors.New("no listeners")

func NewHub(config Config) *Hub {
	return &Hub{config: config, trades: map[string]Trade{}, status: Status{State: Connecting}, changed: make(chan struct{}, 1)}
}

func (h *Hub) Listen(symbols []string) (<-chan Update, func()) {
	added := &listener{symbols: symbols, updates: make(chan Update, h.config.Buffer)}
	h.mutex.Lock()
	h.listeners = append(h.listeners, added)
	h.deliver(added, Update{Event: StatusEvent, Data: h.status})
	for _, symbol := range symbols {
		if trade, ok := h.trades[symbol]; ok {
			h.deliver(added, Update{Event: TradeEvent, Data: trade})
		}
	}
	start := !h.running
	h.running = true
	h.mutex.Unlock()
	h.notify()
	if start {
		go h.run()
	}
	return added.updates, func() { h.remove(added) }
}

func (h *Hub) remove(removed *listener) {
	h.mutex.Lock()
	h.drop(removed)
	h.mutex.Unlock()
	h.notify()
}

func (h *Hub) drop(removed *listener) {
	if index := slices.Index(h.listeners, removed); index >= 0 {
		h.listeners = slices.Delete(h.listeners, index, index+1)
		close(removed.updates)
	}
}

func (h *Hub) deliver(target *listener, update Update) bool {
	select {
	case target.updates <- update:
		return true
	default:
		return false
	}
}

func (h *Hub) publish(update Update, wants func(*listener) bool) {
	h.mutex.Lock()
	var slow []*listener
	for _, target := range h.listeners {
		if wants(target) && !h.deliver(target, update) {
			slow = append(slow, target)
		}
	}
	for _, target := range slow {
		h.drop(target)
	}
	h.mutex.Unlock()
	if len(slow) > 0 {
		h.notify()
	}
}

func (h *Hub) broadcast(status Status) {
	h.mutex.Lock()
	h.status = status
	h.mutex.Unlock()
	h.publish(Update{Event: StatusEvent, Data: status}, func(*listener) bool { return true })
}

func (h *Hub) publishSymbol(symbol string, update Update) {
	h.publish(update, func(target *listener) bool { return slices.Contains(target.symbols, symbol) })
}

func (h *Hub) notify() {
	select {
	case h.changed <- struct{}{}:
	default:
	}
}

func (h *Hub) wanted() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	symbols := make([][]string, len(h.listeners))
	for index, target := range h.listeners {
		symbols[index] = target.symbols
	}
	return wantedSymbols(symbols, h.config.SymbolLimit)
}

func (h *Hub) stopIfIdle() bool {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if len(h.listeners) > 0 {
		return false
	}
	h.running = false
	h.status = Status{State: Connecting}
	return true
}

func (h *Hub) run() {
	attempt := 0
	for {
		err := h.session(&attempt)
		if errors.Is(err, errIdle) {
			return
		}
		code := 0
		var failure *streamError
		if errors.As(err, &failure) {
			code = failure.code
		}
		h.broadcast(Status{State: stateForCode(code), Message: err.Error()})
		time.Sleep(backoff(attempt, code, h.config.BackoffUnit))
		if h.stopIfIdle() {
			return
		}
		attempt++
	}
}

func (h *Hub) session(attempt *int) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn, _, err := websocket.Dial(ctx, h.config.URL, nil)
	if err != nil {
		return fmt.Errorf("alpaca stream connection failed: %w", err)
	}
	defer conn.CloseNow()
	conn.SetReadLimit(streamReadLimit)
	reads := make(chan readResult)
	go readLoop(ctx, conn, reads)
	if err := h.authenticate(ctx, conn, reads); err != nil {
		return err
	}
	*attempt = 0
	return h.stream(ctx, conn, reads)
}

func readLoop(ctx context.Context, conn *websocket.Conn, reads chan<- readResult) {
	for {
		_, data, err := conn.Read(ctx)
		result := readResult{err: err}
		if err == nil {
			result.messages, result.err = parseMessages(data)
		}
		select {
		case reads <- result:
		case <-ctx.Done():
			return
		}
		if result.err != nil {
			return
		}
	}
}

func (h *Hub) authenticate(ctx context.Context, conn *websocket.Conn, reads <-chan readResult) error {
	if err := wsjson.Write(ctx, conn, authRequest{Action: "auth", Key: h.config.KeyID, Secret: h.config.Secret}); err != nil {
		return err
	}
	for result := range reads {
		if result.err != nil {
			return result.err
		}
		for _, received := range result.messages {
			switch {
			case received.kind == errorMessage:
				return &streamError{code: received.code, message: received.text}
			case received.kind == successMessage && received.text == authenticatedReply:
				return nil
			}
		}
	}
	return errors.New("alpaca stream closed before authenticating")
}

func (h *Hub) stream(ctx context.Context, conn *websocket.Conn, reads <-chan readResult) error {
	var current []string
	var idle <-chan time.Time
	for {
		wanted := h.wanted()
		if err := h.resubscribe(ctx, conn, current, wanted); err != nil {
			return err
		}
		current = wanted
		switch {
		case len(wanted) > 0:
			idle = nil
		case idle == nil:
			idle = time.After(h.config.IdleTimeout)
		}
		select {
		case <-h.changed:
		case <-idle:
			if h.stopIfIdle() {
				return errIdle
			}
			idle = nil
		case result := <-reads:
			if result.err != nil {
				return result.err
			}
			if err := h.handle(result.messages); err != nil {
				return err
			}
		}
	}
}

func (h *Hub) resubscribe(ctx context.Context, conn *websocket.Conn, current []string, wanted []string) error {
	subscribe, unsubscribe := subscriptionChanges(current, wanted)
	if len(unsubscribe) > 0 {
		if err := wsjson.Write(ctx, conn, subscriptionRequest{Action: "unsubscribe", Trades: unsubscribe, Bars: unsubscribe, UpdatedBars: unsubscribe}); err != nil {
			return err
		}
	}
	if len(subscribe) > 0 {
		return wsjson.Write(ctx, conn, subscriptionRequest{Action: "subscribe", Trades: subscribe, Bars: subscribe, UpdatedBars: subscribe})
	}
	return nil
}

func (h *Hub) handle(messages []message) error {
	for _, received := range messages {
		switch received.kind {
		case tradeMessage:
			h.mutex.Lock()
			h.trades[received.trade.Symbol] = received.trade
			h.mutex.Unlock()
			h.publishSymbol(received.trade.Symbol, Update{Event: TradeEvent, Data: received.trade})
		case barMessage:
			h.publishSymbol(received.bar.Symbol, Update{Event: BarEvent, Data: received.bar})
		case subscriptionMessage:
			h.markLive()
		case errorMessage:
			if received.code != codeSymbolLimit {
				return &streamError{code: received.code, message: received.text}
			}
			h.broadcast(Status{State: SymbolLimit, Message: received.text})
		}
	}
	return nil
}

func (h *Hub) markLive() {
	h.mutex.Lock()
	live := h.status.State == Live
	h.mutex.Unlock()
	if !live {
		h.broadcast(Status{State: Live})
	}
}
