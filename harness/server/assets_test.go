package server

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	herrors "dari/harness/errors"
	"dari/harness/market"
)

var (
	assetsNow  = time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC)
	someAssets = []market.Asset{{Symbol: "ACME", Name: "Acme", Exchange: "NYSE"}}
	errBroker  = errors.New("broker down")
)

func TestNextAssetsAction(t *testing.T) {
	fresh := assetsNow.Add(-time.Hour)
	old := assetsNow.Add(-25 * time.Hour)
	waiting := assetsNow.Add(time.Minute)
	cases := []struct {
		name  string
		entry assetEntry
		want  assetsAction
	}{
		{"fetches with no list", assetEntry{}, fetchAssets},
		{"serves a list younger than a day", assetEntry{assets: someAssets, fetchedAt: fresh}, serveAssets},
		{"fetches a list a day old", assetEntry{assets: someAssets, fetchedAt: assetsNow.Add(-assetsMaxAge)}, fetchAssets},
		{"serves an old list while another request fetches", assetEntry{assets: someAssets, fetchedAt: old, fetching: true}, serveAssets},
		{"waits with no list while another request fetches", assetEntry{fetching: true}, waitForAssets},
		{"serves an old list during the retry wait", assetEntry{assets: someAssets, fetchedAt: old, retryAt: waiting}, serveAssets},
		{"fails at once with no list during the retry wait", assetEntry{retryAt: waiting, err: errBroker}, failAssets},
		{"fetches again once the retry wait ends", assetEntry{retryAt: assetsNow, err: errBroker}, fetchAssets},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := nextAssetsAction(c.entry, assetsNow); got != c.want {
				t.Fatalf("action = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSettledAssets(t *testing.T) {
	old := assetEntry{assets: someAssets, fetchedAt: assetsNow.Add(-25 * time.Hour), fetching: true}
	cases := []struct {
		name      string
		assets    []market.Asset
		err       error
		abandoned bool
		check     func(assetEntry) bool
	}{
		{"keeps a new list and clears the error", someAssets, nil, false, func(e assetEntry) bool {
			return e.fetchedAt.Equal(assetsNow) && e.err == nil && e.retryAt.IsZero() && !e.fetching
		}},
		{"keeps the old list and waits after a failure", nil, errBroker, false, func(e assetEntry) bool {
			return e.assets != nil && e.retryAt.Equal(assetsNow.Add(assetsRetryDelay)) && errors.Is(e.err, errBroker) && !e.fetching
		}},
		{"sets no retry wait when the caller gave up", nil, context.Canceled, true, func(e assetEntry) bool {
			return e.retryAt.IsZero() && e.err == nil && !e.fetching
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := settledAssets(old, c.assets, c.err, c.abandoned, assetsNow); !c.check(got) {
				t.Fatalf("entry = %+v", got)
			}
		})
	}
}

type assetsBroker struct {
	market.Broker
	calls   atomic.Int32
	release chan struct{}
	err     error
}

func (b *assetsBroker) Assets(_ context.Context) ([]market.Asset, error) {
	b.calls.Add(1)
	if b.release != nil {
		<-b.release
	}
	return someAssets, b.err
}

func TestAssetCacheServesTheOldListWhenTheBrokerFails(t *testing.T) {
	broker := &assetsBroker{err: errBroker}
	cache := &assetCache{entry: assetEntry{assets: someAssets, fetchedAt: assetsNow.Add(-25 * time.Hour)}}
	now := func() time.Time { return assetsNow }
	for range 2 {
		response, err := cache.list(t.Context(), broker, now)
		if err != nil || !response.Stale || len(response.Assets) != 1 {
			t.Fatalf("response = %+v, err = %v", response, err)
		}
	}
	if broker.calls.Load() != 1 {
		t.Fatalf("broker called %d times, want once before the retry wait", broker.calls.Load())
	}
}

func TestAssetCacheFailsWithNoList(t *testing.T) {
	broker := &assetsBroker{err: errBroker}
	cache := &assetCache{}
	now := func() time.Time { return assetsNow }
	for range 2 {
		_, err := cache.list(t.Context(), broker, now)
		var harnessErr *herrors.Error
		if !errors.As(err, &harnessErr) || harnessErr.Code != herrors.BrokerRequest {
			t.Fatalf("err = %v", err)
		}
	}
	if broker.calls.Load() != 1 {
		t.Fatalf("broker called %d times, want once before the retry wait", broker.calls.Load())
	}
}

func TestAssetCacheFetchesOnceForConcurrentRequests(t *testing.T) {
	broker := &assetsBroker{release: make(chan struct{})}
	cache := &assetCache{}
	now := func() time.Time { return assetsNow }
	var group sync.WaitGroup
	failures := make(chan error, 5)
	for range 5 {
		group.Go(func() {
			response, err := cache.list(t.Context(), broker, now)
			if err != nil || len(response.Assets) != 1 {
				failures <- errors.Join(err, errors.New("no list"))
			}
		})
	}
	for broker.calls.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(10 * time.Millisecond)
	close(broker.release)
	group.Wait()
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	if broker.calls.Load() != 1 {
		t.Fatalf("broker called %d times, want once", broker.calls.Load())
	}
}

func TestAssetCacheReturnsWhenTheCallerGivesUp(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	broker := &assetsBroker{err: context.Canceled}
	cache := &assetCache{}
	returned := make(chan error, 1)
	go func() {
		_, err := cache.list(ctx, broker, func() time.Time { return assetsNow })
		returned <- err
	}()
	select {
	case err := <-returned:
		var harnessErr *herrors.Error
		if !errors.As(err, &harnessErr) || harnessErr.Code != herrors.BrokerRequest {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("list kept fetching after the caller gave up")
	}
	if next := nextAssetsAction(cache.entry, assetsNow); next != fetchAssets {
		t.Fatalf("next action = %v, want a fresh fetch for the next caller", next)
	}
}
