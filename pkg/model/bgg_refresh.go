package model

import (
	"time"

	"gorm.io/gorm"
)

const DefaultBGGRefreshTTLDays = 60

type BoardgameBGGRefresh struct {
	BoardgameId int64     `gorm:"primaryKey;column:boardgame_id" json:"boardgame_id"`
	RefreshedAt time.Time `json:"refreshed_at"`
	TtlDays     int       `json:"ttl_days"`
}

func (BoardgameBGGRefresh) TableName() string {
	return "tboardgame_bgg_refresh"
}

func BGGRefreshDue(db *gorm.DB, boardgameId int64) (bool, error) {
	var row BoardgameBGGRefresh
	err := db.First(&row, "boardgame_id = ?", boardgameId).Error
	if err == gorm.ErrRecordNotFound {
		return true, nil
	}
	if err != nil {
		return false, err
	}

	ttl := row.TtlDays
	if ttl <= 0 {
		ttl = DefaultBGGRefreshTTLDays
	}

	return time.Now().After(row.RefreshedAt.AddDate(0, 0, ttl)), nil
}

func MarkBGGRefreshed(db *gorm.DB, boardgameId int64) error {
	now := time.Now()
	row := BoardgameBGGRefresh{
		BoardgameId: boardgameId,
		RefreshedAt: now,
		TtlDays:     DefaultBGGRefreshTTLDays,
	}
	return db.Save(&row).Error
}
