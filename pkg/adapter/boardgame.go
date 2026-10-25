package adapter

import (
	"context"
	"reflect"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"gorm.io/gorm"
)

func refreshBoardgameBGGIfNeeded(db *gorm.DB, m model.Routable, id int64) error {
	if reflect.TypeOf(m) != reflect.TypeOf(model.Boardgame{}) {
		return nil
	}

	_, err := bgg.RefreshBoardgameIfDue(context.Background(), db, id)
	return err
}
