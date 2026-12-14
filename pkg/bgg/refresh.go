package bgg

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"gorm.io/gorm"
)

var ErrRefreshSkipped = errors.New("bgg refresh skipped due to rate limit")

// RefreshBoardgameIfDue updates tboardgames from the BGG API when the per-game TTL
// has expired or bgg_data is missing. Blocks until the global BGG rate gate allows a call.
func RefreshBoardgameIfDue(ctx context.Context, db *gorm.DB, id int64) (map[string]any, error) {
	return refreshBoardgameIfDue(ctx, db, id, false)
}

// RefreshBoardgameIfDueBestEffort is like RefreshBoardgameIfDue but does not wait on the
// global BGG rate gate and respects the per-inbound-request budget (when present).
func RefreshBoardgameIfDueBestEffort(ctx context.Context, db *gorm.DB, id int64) (map[string]any, error) {
	return refreshBoardgameIfDue(ctx, db, id, true)
}

func refreshBoardgameIfDue(ctx context.Context, db *gorm.DB, id int64, bestEffort bool) (map[string]any, error) {
	boardgame := model.Boardgame{}

	need, err := model.BoardgameBGGLiveRefreshNeeded(db, id)
	if err != nil {
		return nil, err
	}
	if !need {
		data, err := boardgame.LoadBGGData(db, id)
		if err != nil {
			return nil, err
		}
		return data, nil
	}

	if bestEffort {
		if !model.ConsumeInboundBGGRefreshBudget(ctx) {
			model.NoteBGGRefreshSkipped(ctx, id, "inbound_budget")
			return loadBGGDataOrNil(db, id), ErrRefreshSkipped
		}
		if !tryAcquireBGGAPI() {
			model.RestoreInboundBGGRefreshBudget(ctx)
			model.NoteBGGRefreshSkipped(ctx, id, "rate_limit")
			return loadBGGDataOrNil(db, id), ErrRefreshSkipped
		}
	} else {
		if err := waitForBGGAPI(ctx); err != nil {
			return nil, err
		}
	}

	client := NewClient(config.Cfg.BggToken)
	data, err := client.GetThing(ctx, id)
	if err != nil {
		model.NoteBGGRefreshFailed(ctx, id, err.Error())
		return nil, err
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	_, err = boardgame.UpsertBGGData(db, id, raw)
	if err != nil {
		return nil, err
	}
	if _, err := model.RepairBoardgameBGGDenorm(db, id); err != nil {
		return nil, err
	}

	if err := model.MarkBGGRefreshed(db, id); err != nil {
		return nil, err
	}

	model.NoteBGGRefreshed(ctx, id)

	return data, nil
}

func loadBGGDataOrNil(db *gorm.DB, id int64) map[string]any {
	data, err := model.Boardgame{}.LoadBGGData(db, id)
	if err != nil {
		return nil
	}
	return data
}
