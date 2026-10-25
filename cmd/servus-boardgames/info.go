package main

import (
	"context"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
)

func GetBoardgameInfo(req *model.Map, res *model.Map) error {
	id, err := req.GetInt64("id")
	if err != nil {
		return err
	}

	gorm, err := req.GetGorm()
	if err != nil {
		return err
	}

	data, err := bgg.RefreshBoardgameIfDue(context.Background(), gorm, id)
	if err != nil {
		return err
	}

	res.SetInternal(data)
	return nil
}
