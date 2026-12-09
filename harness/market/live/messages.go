package live

import (
	"encoding/json"
	"fmt"
	"time"
)

type Trade struct {
	Symbol string    `json:"symbol"`
	Time   time.Time `json:"time"`
	Price  float64   `json:"price"`
	Size   float64   `json:"size"`
}

type MinuteBar struct {
	Symbol string    `json:"symbol"`
	Time   time.Time `json:"time"`
	Open   float64   `json:"open"`
	High   float64   `json:"high"`
	Low    float64   `json:"low"`
	Close  float64   `json:"close"`
	Volume float64   `json:"volume"`
}

type messageKind int

const (
	tradeMessage messageKind = iota
	barMessage
	successMessage
	subscriptionMessage
	errorMessage
)

type message struct {
	kind  messageKind
	trade Trade
	bar   MinuteBar
	text  string
	code  int
}

type messageType struct {
	T    string          `json:"T"`
	Time json.RawMessage `json:"t"`
}

type rawTrade struct {
	Type   string    `json:"T"`
	Symbol string    `json:"S"`
	Time   time.Time `json:"t"`
	Price  float64   `json:"p"`
	Size   float64   `json:"s"`
}

type rawBar struct {
	Type   string    `json:"T"`
	Symbol string    `json:"S"`
	Time   time.Time `json:"t"`
	Open   float64   `json:"o"`
	High   float64   `json:"h"`
	Low    float64   `json:"l"`
	Close  float64   `json:"c"`
	Volume float64   `json:"v"`
}

type rawControl struct {
	Message string `json:"msg"`
	Code    int    `json:"code"`
}

func parseMessages(data []byte) ([]message, error) {
	var entries []json.RawMessage
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("alpaca stream message is not a JSON array of messages: %w", err)
	}
	messages := make([]message, 0, len(entries))
	for _, entry := range entries {
		parsed, known, err := parseMessage(entry)
		if err != nil {
			return nil, err
		}
		if known {
			messages = append(messages, parsed)
		}
	}
	return messages, nil
}

func parseMessage(entry json.RawMessage) (message, bool, error) {
	var kind messageType
	if err := json.Unmarshal(entry, &kind); err != nil {
		return message{}, false, fmt.Errorf("alpaca stream message %s: %w", entry, err)
	}
	switch kind.T {
	case "t":
		var trade rawTrade
		err := json.Unmarshal(entry, &trade)
		return message{kind: tradeMessage, trade: Trade{Symbol: trade.Symbol, Time: trade.Time, Price: trade.Price, Size: trade.Size}}, true, err
	case "b", "u":
		var bar rawBar
		err := json.Unmarshal(entry, &bar)
		return message{kind: barMessage, bar: MinuteBar{Symbol: bar.Symbol, Time: bar.Time, Open: bar.Open, High: bar.High, Low: bar.Low, Close: bar.Close, Volume: bar.Volume}}, true, err
	case "success", "subscription", "error":
		var control rawControl
		err := json.Unmarshal(entry, &control)
		return message{kind: controlKinds[kind.T], text: control.Message, code: control.Code}, true, err
	default:
		return message{}, false, nil
	}
}

var controlKinds = map[string]messageKind{"success": successMessage, "subscription": subscriptionMessage, "error": errorMessage}

type authRequest struct {
	Action string `json:"action"`
	Key    string `json:"key"`
	Secret string `json:"secret"`
}

type subscriptionRequest struct {
	Action      string   `json:"action"`
	Trades      []string `json:"trades"`
	Bars        []string `json:"bars"`
	UpdatedBars []string `json:"updatedBars"`
}
