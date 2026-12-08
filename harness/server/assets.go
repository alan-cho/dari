package server

import (
	"context"
	"sync"
	"time"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/market"
)

const (
	assetsMaxAge     = 24 * time.Hour
	assetsRetryDelay = 5 * time.Minute
)

type assetsAction int

const (
	serveAssets assetsAction = iota
	failAssets
	waitForAssets
	fetchAssets
)

type assetEntry struct {
	assets    []market.Asset
	fetchedAt time.Time
	err       error
	retryAt   time.Time
	fetching  bool
}

type assetCache struct {
	mutex   sync.Mutex
	entry   assetEntry
	fetched chan struct{}
}

func nextAssetsAction(entry assetEntry, now time.Time) assetsAction {
	hasList := entry.assets != nil
	switch {
	case hasList && now.Sub(entry.fetchedAt) < assetsMaxAge:
		return serveAssets
	case entry.fetching && hasList:
		return serveAssets
	case entry.fetching:
		return waitForAssets
	case now.Before(entry.retryAt) && hasList:
		return serveAssets
	case now.Before(entry.retryAt):
		return failAssets
	}
	return fetchAssets
}

func settledAssets(entry assetEntry, assets []market.Asset, err error, abandoned bool, now time.Time) assetEntry {
	entry.fetching = false
	switch {
	case abandoned:
		return entry
	case err != nil:
		entry.err = err
		entry.retryAt = now.Add(assetsRetryDelay)
		return entry
	}
	if assets == nil {
		assets = []market.Asset{}
	}
	return assetEntry{assets: assets, fetchedAt: now}
}

func assetsResponse(entry assetEntry, now time.Time) api.AssetsResponse {
	return api.AssetsResponse{Assets: entry.assets, FetchedAt: entry.fetchedAt, Stale: now.Sub(entry.fetchedAt) >= assetsMaxAge}
}

func (c *assetCache) list(ctx context.Context, broker market.Broker, now func() time.Time) (api.AssetsResponse, error) {
	for {
		c.mutex.Lock()
		entry := c.entry
		switch nextAssetsAction(entry, now()) {
		case serveAssets:
			c.mutex.Unlock()
			return assetsResponse(entry, now()), nil
		case failAssets:
			c.mutex.Unlock()
			return api.AssetsResponse{}, herrors.New(herrors.BrokerRequest, entry.err)
		case waitForAssets:
			fetched := c.fetched
			c.mutex.Unlock()
			select {
			case <-fetched:
			case <-ctx.Done():
				return api.AssetsResponse{}, herrors.New(herrors.BrokerRequest, ctx.Err())
			}
		case fetchAssets:
			c.entry.fetching = true
			fetched := make(chan struct{})
			c.fetched = fetched
			c.mutex.Unlock()
			assets, err := broker.Assets(ctx)
			c.mutex.Lock()
			c.entry = settledAssets(c.entry, assets, err, ctx.Err() != nil, now())
			close(fetched)
			c.mutex.Unlock()
			if ctx.Err() != nil {
				return api.AssetsResponse{}, herrors.New(herrors.BrokerRequest, ctx.Err())
			}
		}
	}
}

func marketAssets(ctx context.Context, reads Reads, cache *assetCache) (api.AssetsResponse, error) {
	if err := requireBroker(reads); err != nil {
		return api.AssetsResponse{}, err
	}
	return cache.list(ctx, reads.Broker, time.Now)
}
