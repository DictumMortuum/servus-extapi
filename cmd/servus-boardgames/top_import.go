package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
)

func ImportTopRanksFromHTML(req *model.Map, res *model.Map) error {
	body, err := req.GetByte("body")
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return fmt.Errorf("request body required (saved BGG browse/boardgame HTML)")
	}

	rows, err := bgg.ParseBrowseBoardgameHTML(bytes.NewReader(body))
	if err != nil {
		return err
	}

	gorm, err := req.GetGorm()
	if err != nil {
		return err
	}

	result, err := bgg.ApplyBrowseRanks(gorm, rows)
	if err != nil {
		return err
	}

	if RDB, err := req.GetRedis(); err == nil {
		_ = RDB.Del(context.Background(), "GetPopularGames").Err()
	}

	res.Set("options", map[string]any{
		"parsed":   len(rows),
		"cleared":  result.Cleared,
		"updated":  result.Updated,
		"inserted": result.Inserted,
	})
	return nil
}