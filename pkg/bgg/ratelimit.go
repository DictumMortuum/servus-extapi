package bgg

import (
	"context"
	"sync"
	"time"
)

// BGGAPIRequestInterval matches BGG wiki guidance for the XML API (≥5s between requests).
// See https://boardgamegeek.com/wiki/page/BGG_XML_API
const BGGAPIRequestInterval = 5 * time.Second

var bggAPIGate struct {
	mu       sync.Mutex
	lastCall time.Time
}

func tryAcquireBGGAPI() bool {
	bggAPIGate.mu.Lock()
	defer bggAPIGate.mu.Unlock()

	now := time.Now()
	if !bggAPIGate.lastCall.IsZero() && now.Sub(bggAPIGate.lastCall) < BGGAPIRequestInterval {
		return false
	}

	bggAPIGate.lastCall = now
	return true
}

func waitForBGGAPI(ctx context.Context) error {
	for {
		if tryAcquireBGGAPI() {
			return nil
		}

		wait := BGGAPIRequestInterval
		if !bggAPIGate.lastCall.IsZero() {
			elapsed := time.Since(bggAPIGate.lastCall)
			if elapsed < BGGAPIRequestInterval {
				wait = BGGAPIRequestInterval - elapsed
			}
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
