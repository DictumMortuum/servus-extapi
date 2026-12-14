package model

import (
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EurovisionParticipation struct {
	Id          int64     `gorm:"primaryKey" json:"id,omitempty"`
	Email       string    `json:"email" gorm:"uniqueIndex:uk_eurovision_participation_email_category_year"`
	BoardgameId int64     `json:"boardgame_id"`
	Category    string    `json:"category" gorm:"uniqueIndex:uk_eurovision_participation_email_category_year"`
	Year        int       `json:"year" gorm:"uniqueIndex:uk_eurovision_participation_email_category_year;not null;default:2026"`
	Boardgame   Boardgame `json:"boardgame"`
}

func (EurovisionParticipation) TableName() string {
	return "teurovisionparticipation"
}

func (EurovisionParticipation) DefaultFilter(db *gorm.DB) *gorm.DB {
	return db
}

func (EurovisionParticipation) List(db *gorm.DB, scopes ...func(*gorm.DB) *gorm.DB) (any, error) {
	var data []EurovisionParticipation
	rs := db.Scopes(scopes...).Preload("Boardgame").Find(&data)
	return data, rs.Error
}

func (EurovisionParticipation) Get(db *gorm.DB, id int64) (any, error) {
	var data EurovisionParticipation
	rs := db.Preload("Boardgame").First(&data, id)
	return data, rs.Error
}

func (obj EurovisionParticipation) Update(db *gorm.DB, id int64, body []byte) (any, error) {
	model := EurovisionParticipation{
		Id: id,
	}

	var payload EurovisionParticipation
	err := json.Unmarshal(body, &payload)
	if err != nil {
		return nil, err
	}

	rs := db.Model(&model).Updates(payload)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return obj.Get(db, id)
}

func (EurovisionParticipation) Create(db *gorm.DB, body []byte) (any, error) {
	var payload EurovisionParticipation
	err := json.Unmarshal(body, &payload)
	if err != nil {
		return nil, err
	}

	applyEurovisionYearDefault(&payload.Year)

	rs := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "email"}, {Name: "category"}, {Name: "year"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"boardgame_id",
		}),
	}).Create(&payload)
	if rs.Error != nil {
		return nil, rs.Error
	}

	reload := func() (EurovisionParticipation, error) {
		var saved EurovisionParticipation
		err := db.Where("email = ? AND category = ? AND year = ?", payload.Email, payload.Category, payload.Year).
			Preload("Boardgame").First(&saved).Error
		return saved, err
	}

	saved, err := reload()
	if err == nil {
		return saved, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Legacy UNIQUE (email, category) without year: ON DUPLICATE KEY updates the old-year row,
	// so the row for payload.Year never exists and reload fails with record not found.
	var legacy EurovisionParticipation
	if legacyErr := db.Where("email = ? AND category = ?", payload.Email, payload.Category).
		First(&legacy).Error; legacyErr == nil && legacy.Year != payload.Year {
		return nil, fmt.Errorf(
			"nomination for category %q already exists for year %d; cannot add year %d until legacy UNIQUE(email, category) is dropped (use unique on email, category, year)",
			payload.Category, legacy.Year, payload.Year,
		)
	}

	return nil, fmt.Errorf("nomination not found after save")
}

func (obj EurovisionParticipation) Delete(db *gorm.DB, id int64) (any, error) {
	data, err := obj.Get(db, id)
	if err != nil {
		return nil, err
	}

	rs := db.Delete(&EurovisionParticipation{}, id)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return data, nil
}

func GetEurovisionParticipationsByUserId(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	id, err := req.GetString("id")
	if err != nil {
		return err
	}

	year, err := parseEurovisionYear(req)
	if err != nil {
		return err
	}

	var data EurovisionParticipation
	rs := DB.Preload("Boardgame").Where("email = ? AND year = ?", id, year).First(&data)
	if errors.Is(rs.Error, gorm.ErrRecordNotFound) {
		res.Set("data", EurovisionParticipation{})
		return nil
	}
	if rs.Error != nil {
		return rs.Error
	}

	res.Set("data", data)
	return nil
}
