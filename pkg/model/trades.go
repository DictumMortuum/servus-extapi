package model

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Trade struct {
	Id          int64     `gorm:"primaryKey" json:"id"`
	BoardgameId int64     `json:"boardgame_id"`
	Name        string    `json:"name"`
	Image       string    `json:"image"`
	Year        *int64    `json:"year,omitempty"`
	UserId      string    `json:"user_id"`
	Condition   string    `json:"condition"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Trade) TableName() string {
	return "ttrades"
}

func (Trade) DefaultFilter(db *gorm.DB) *gorm.DB {
	return db
}

func (Trade) List(db *gorm.DB, scopes ...func(*gorm.DB) *gorm.DB) (any, error) {
	var data []Trade
	rs := db.Scopes(scopes...).Order("created_at DESC").Find(&data)
	return data, rs.Error
}

func (Trade) Get(db *gorm.DB, id int64) (any, error) {
	var data Trade
	rs := db.First(&data, id)
	return data, rs.Error
}

func (obj Trade) Update(db *gorm.DB, id int64, body []byte) (any, error) {
	model := Trade{
		Id: id,
	}

	var payload Trade
	err := json.Unmarshal(body, &payload)
	if err != nil {
		return nil, err
	}

	rs := db.Model(&model).Updates(map[string]any{
		"BoardgameId": payload.BoardgameId,
		"Name":        payload.Name,
		"Image":       payload.Image,
		"Year":        payload.Year,
		"UserId":      payload.UserId,
		"Condition":   payload.Condition,
		"Notes":       payload.Notes,
	})
	if rs.Error != nil {
		return nil, rs.Error
	}

	return obj.Get(db, id)
}

func (Trade) Create(db *gorm.DB, body []byte) (any, error) {
	var payload Trade
	err := json.Unmarshal(body, &payload)
	if err != nil {
		return nil, err
	}

	payload.Id = 0
	if payload.CreatedAt.IsZero() {
		payload.CreatedAt = time.Now().UTC()
	}

	rs := db.Create(&payload)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return payload, nil
}

func (obj Trade) Delete(db *gorm.DB, id int64) (any, error) {
	data, err := obj.Get(db, id)
	if err != nil {
		return nil, err
	}

	rs := db.Delete(&Trade{}, id)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return data, nil
}
