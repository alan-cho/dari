package market

import (
	"fmt"
	"time"
)

type Feed string

const (
	IEXFeed  Feed = "iex"
	SIPFeed  Feed = "sip"
	TestFeed Feed = "test"
)

const (
	alpacaStreamURL  = "wss://stream.data.alpaca.markets/v2/"
	iexSymbolLimit   = 30
	unlimitedSymbols = 0
)

var Feeds = []Feed{IEXFeed, SIPFeed, TestFeed}

func ParseFeed(raw string) (Feed, error) {
	for _, feed := range Feeds {
		if string(feed) == raw {
			return feed, nil
		}
	}
	return "", fmt.Errorf("live feed %q must be one of %v", raw, Feeds)
}

func (f Feed) StreamURL() string {
	return alpacaStreamURL + string(f)
}

func (f Feed) SymbolLimit() int {
	if f == SIPFeed {
		return unlimitedSymbols
	}
	return iexSymbolLimit
}

func (f Feed) quoteFeed() string {
	if f == SIPFeed {
		return string(SIPFeed)
	}
	return string(IEXFeed)
}

func (f Feed) Seam(now time.Time) (time.Time, bool) {
	if f == SIPFeed {
		return time.Time{}, false
	}
	return now.Add(-sipDelay).Truncate(time.Minute), true
}

func (f Feed) historyEnd(end time.Time, now time.Time) time.Time {
	if f == SIPFeed {
		return end
	}
	return sipEnd(end, now)
}
