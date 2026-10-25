package bgg

import (
	"context"
	"encoding/json"

	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"gorm.io/gorm"
)

// RefreshBoardgameIfDue updates tboardgames from the BGG API when the per-game TTL
// has expired or bgg_data is missing. Returns the current bgg_data map when the info
// endpoint needs it; callers that only need denormalized columns can ignore the result.
func RefreshBoardgameIfDue(ctx context.Context, db *gorm.DB, id int64) (map[string]any, error) {
	boardgame := model.Boardgame{}

	due, err := model.BGGRefreshDue(db, id)
	if err != nil {
		return nil, err
	}

	if !due {
		data, err := boardgame.LoadBGGData(db, id)
		if err != nil {
			return nil, err
		}
		if data != nil {
			return data, nil
		}
	}

	client := NewClient(config.Cfg.BggToken)
	data, err := client.GetThing(ctx, id)
	if err != nil {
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

	if err := model.MarkBGGRefreshed(db, id); err != nil {
		return nil, err
	}

	return data, nil
}
