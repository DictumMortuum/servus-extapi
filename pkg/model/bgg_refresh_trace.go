package model

import (
	"context"
	"encoding/json"
	"log"
	"sync"
)

type BGGRefreshSkip struct {
	BggID  int64  `json:"bgg_id"`
	Reason string `json:"reason"`
}

type BGGRefreshFail struct {
	BggID  int64  `json:"bgg_id"`
	Reason string `json:"reason"`
}

// BGGRefreshTrace records live BGG API refresh attempts for one inbound HTTP request.
type BGGRefreshTrace struct {
	mu        sync.Mutex
	Refreshed []int64          `json:"refreshed"`
	Pending   []int64          `json:"pending,omitempty"`
	Skipped   []BGGRefreshSkip `json:"skipped,omitempty"`
	Failed    []BGGRefreshFail `json:"failed,omitempty"`
}

type bggRefreshTraceKey struct{}

func WithBGGRefreshTrace(ctx context.Context) (context.Context, *BGGRefreshTrace) {
	if ctx == nil {
		ctx = context.Background()
	}
	if raw := ctx.Value(bggRefreshTraceKey{}); raw != nil {
		if trace, ok := raw.(*BGGRefreshTrace); ok {
			return ctx, trace
		}
	}
	trace := &BGGRefreshTrace{}
	return context.WithValue(ctx, bggRefreshTraceKey{}, trace), trace
}

func BGGRefreshTraceFromContext(ctx context.Context) *BGGRefreshTrace {
	if ctx == nil {
		return nil
	}
	raw := ctx.Value(bggRefreshTraceKey{})
	trace, _ := raw.(*BGGRefreshTrace)
	return trace
}

func NoteBGGRefreshed(ctx context.Context, bggID int64) {
	trace := BGGRefreshTraceFromContext(ctx)
	if trace == nil {
		log.Printf("bgg refresh completed: bgg_id=%d", bggID)
		return
	}
	trace.mu.Lock()
	trace.Refreshed = append(trace.Refreshed, bggID)
	trace.mu.Unlock()
	log.Printf("bgg refresh completed: bgg_id=%d", bggID)
}

func NoteBGGRefreshSkipped(ctx context.Context, bggID int64, reason string) {
	trace := BGGRefreshTraceFromContext(ctx)
	if trace == nil {
		return
	}
	trace.mu.Lock()
	trace.Skipped = append(trace.Skipped, BGGRefreshSkip{BggID: bggID, Reason: reason})
	trace.mu.Unlock()
}

func SetBGGRefreshPending(ctx context.Context, ids []int64) {
	trace := BGGRefreshTraceFromContext(ctx)
	if trace == nil || len(ids) == 0 {
		return
	}
	trace.mu.Lock()
	trace.Pending = append([]int64(nil), ids...)
	trace.mu.Unlock()
}

func NoteBGGRefreshFailed(ctx context.Context, bggID int64, reason string) {
	trace := BGGRefreshTraceFromContext(ctx)
	if trace == nil {
		return
	}
	trace.mu.Lock()
	trace.Failed = append(trace.Failed, BGGRefreshFail{BggID: bggID, Reason: reason})
	trace.mu.Unlock()
}

func SetBGGRefreshTraceHeader(res *Map, trace *BGGRefreshTrace) {
	if res == nil || trace == nil {
		return
	}
	raw, err := json.Marshal(trace)
	if err != nil {
		return
	}
	res.Headers["X-BGG-Refresh-Trace"] = string(raw)
}
