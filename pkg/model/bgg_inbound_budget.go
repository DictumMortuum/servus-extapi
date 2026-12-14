package model

import "context"

// MaxBGGAPIFetchesPerInboundRequest limits live BGG API calls per extapi HTTP handler.
// Extra games are skipped (enrichment falls back to cached/missing DB rows).
const MaxBGGAPIFetchesPerInboundRequest = 2

// MaxBGGAPIFetchesPerTierListRequest allows more refreshes when loading one user's tier list (~100 games).
const MaxBGGAPIFetchesPerTierListRequest = 20

type inboundBGGBudget struct {
	remaining int
}

type inboundBGGBudgetKey struct{}

func WithInboundBGGRefreshBudget(ctx context.Context) context.Context {
	return WithInboundBGGRefreshBudgetLimit(ctx, MaxBGGAPIFetchesPerInboundRequest)
}

func WithInboundBGGRefreshBudgetLimit(ctx context.Context, limit int) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if limit <= 0 {
		limit = MaxBGGAPIFetchesPerInboundRequest
	}
	if raw := ctx.Value(inboundBGGBudgetKey{}); raw != nil {
		return ctx
	}
	return context.WithValue(ctx, inboundBGGBudgetKey{}, &inboundBGGBudget{
		remaining: limit,
	})
}

func ConsumeInboundBGGRefreshBudget(ctx context.Context) bool {
	if ctx == nil {
		return true
	}
	raw := ctx.Value(inboundBGGBudgetKey{})
	if raw == nil {
		return true
	}
	b, ok := raw.(*inboundBGGBudget)
	if !ok {
		return true
	}
	if b.remaining <= 0 {
		return false
	}
	b.remaining--
	return true
}

func RestoreInboundBGGRefreshBudget(ctx context.Context) {
	if ctx == nil {
		return
	}
	raw := ctx.Value(inboundBGGBudgetKey{})
	b, ok := raw.(*inboundBGGBudget)
	if !ok || b == nil {
		return
	}
	b.remaining++
}
