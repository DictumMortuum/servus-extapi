package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Entry struct {
	Id             int64          `gorm:"primaryKey" json:"id"`
	Tool           string         `gorm:"type:varchar(64);not null;index:idx_tentries_tool_created" json:"tool"`
	UserIdentifier *string        `gorm:"type:varchar(128);index:idx_tentries_user" json:"user_identifier"`
	Content        string         `gorm:"type:text" json:"content"`
	Data           datatypes.JSON `gorm:"serializer:json" json:"data"`
	CreatedAt      time.Time      `gorm:"index:idx_tentries_tool_created,sort:desc" json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (Entry) TableName() string {
	return "tentries"
}

func (Entry) DefaultFilter(db *gorm.DB) *gorm.DB {
	return db
}

func normalizeEntryUserIdentifier(u *string) *string {
	if u == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*u)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeEntryData(raw datatypes.JSON) datatypes.JSON {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return datatypes.JSON("{}")
	}
	return raw
}

func (Entry) List(db *gorm.DB, scopes ...func(*gorm.DB) *gorm.DB) (any, error) {
	var data []Entry
	rs := db.Scopes(scopes...).Order("created_at DESC").Find(&data)
	return data, rs.Error
}

func (Entry) Get(db *gorm.DB, id int64) (any, error) {
	var data Entry
	rs := db.First(&data, id)
	return data, rs.Error
}

func (obj Entry) Update(db *gorm.DB, id int64, body []byte) (any, error) {
	model := Entry{
		Id: id,
	}

	var payload Entry
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	updates := map[string]any{
		"user_identifier": normalizeEntryUserIdentifier(payload.UserIdentifier),
		"content":         payload.Content,
		"data":            normalizeEntryData(payload.Data),
		"updated_at":      time.Now().UTC(),
	}
	if tool := strings.TrimSpace(payload.Tool); tool != "" {
		updates["tool"] = tool
	}

	rs := db.Model(&model).Updates(updates)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return obj.Get(db, id)
}

func (Entry) Create(db *gorm.DB, body []byte) (any, error) {
	var payload Entry
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	payload.Tool = strings.TrimSpace(payload.Tool)
	if payload.Tool == "" {
		return nil, fmt.Errorf("tool required")
	}

	payload.Id = 0
	payload.UserIdentifier = normalizeEntryUserIdentifier(payload.UserIdentifier)
	payload.Data = normalizeEntryData(payload.Data)

	now := time.Now().UTC()
	if payload.CreatedAt.IsZero() {
		payload.CreatedAt = now
	}
	payload.UpdatedAt = now

	rs := db.Create(&payload)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return payload, nil
}

func (obj Entry) Delete(db *gorm.DB, id int64) (any, error) {
	data, err := obj.Get(db, id)
	if err != nil {
		return nil, err
	}

	rs := db.Delete(&Entry{}, id)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return data, nil
}
