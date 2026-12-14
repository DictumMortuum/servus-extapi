package model

import (
	"encoding/json"
	"errors"

	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EurovisionVote struct {
	Id       int64          `gorm:"primaryKey" json:"id"`
	Email    string         `json:"email" gorm:"uniqueIndex:uk_eurovision_vote_email_year"`
	Year     int            `json:"year" gorm:"uniqueIndex:uk_eurovision_vote_email_year;not null;default:2026"`
	Included bool           `json:"included"`
	Votes    datatypes.JSON `gorm:"serializer:json" json:"votes"`
}

func (EurovisionVote) TableName() string {
	return "teurovisionvotes"
}

func (EurovisionVote) DefaultFilter(db *gorm.DB) *gorm.DB {
	return db
}

func (EurovisionVote) List(db *gorm.DB, scopes ...func(*gorm.DB) *gorm.DB) (any, error) {
	var data []EurovisionVote
	rs := db.Scopes(scopes...).Find(&data)
	return data, rs.Error
}

func (EurovisionVote) Get(db *gorm.DB, id int64) (any, error) {
	var data EurovisionVote
	rs := db.First(&data, id)
	return data, rs.Error
}

func GetEurovisionVoteByUserId(req *Map, res *Map) error {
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

	var data EurovisionVote
	rs := DB.Where("email = ? AND year = ?", id, year).First(&data)
	if errors.Is(rs.Error, gorm.ErrRecordNotFound) {
		res.Set("data", EurovisionVote{
			Votes: datatypes.JSON([]byte(`[]`)),
		})
		return nil
	}
	if rs.Error != nil {
		return rs.Error
	}

	res.Set("data", data)
	return nil
}

func (obj EurovisionVote) Update(db *gorm.DB, id int64, body []byte) (any, error) {
	model := EurovisionVote{
		Id: id,
	}

	var payload EurovisionVote
	err := json.Unmarshal(body, &payload)
	if err != nil {
		return nil, err
	}

	// https://stackoverflow.com/questions/56653423/gorm-doesnt-update-boolean-field-to-false
	rs := db.Model(&model).Updates(map[string]any{
		"Email":    payload.Email,
		"Year":     payload.Year,
		"Included": payload.Included,
		"Votes":    payload.Votes,
	})
	if rs.Error != nil {
		return nil, rs.Error
	}

	return obj.Get(db, id)
}

func (EurovisionVote) Create(db *gorm.DB, body []byte) (any, error) {
	var payload EurovisionVote
	err := json.Unmarshal(body, &payload)
	if err != nil {
		return nil, err
	}

	applyEurovisionYearDefault(&payload.Year)

	rs := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "email"}, {Name: "year"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"included",
			"votes",
		}),
	}).Create(&payload)
	if rs.Error != nil {
		return nil, rs.Error
	}

	var saved EurovisionVote
	if err := db.Where("email = ? AND year = ?", payload.Email, payload.Year).First(&saved).Error; err != nil {
		return nil, err
	}

	return saved, nil
}

func (obj EurovisionVote) Delete(db *gorm.DB, id int64) (any, error) {
	data, err := obj.Get(db, id)
	if err != nil {
		return nil, err
	}

	rs := db.Delete(&EurovisionVote{}, id)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return data, nil
}

func GetEurovisionVotes(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	year, err := parseEurovisionYear(req)
	if err != nil {
		return err
	}

	var participations []EurovisionParticipation
	rs := DB.Preload("Boardgame").Where("year = ?", year).Find(&participations)
	if rs.Error != nil {
		return rs.Error
	}

	type temp_res struct {
		Flag        string   `json:"flag"`
		Email       []string `json:"email"`
		Name        string   `json:"name"`
		Votes       int      `json:"votes"`
		BoardgameId int64    `json:"boardgame_id"`
	}

	result_party := map[string]temp_res{}
	result_mid := map[string]temp_res{}
	result_heavy := map[string]temp_res{}

	for _, item := range participations {
		switch item.Category {
		case "partyGame":
			result_party[item.Boardgame.Name] = temp_res{
				Flag:        item.Boardgame.Square200,
				Email:       []string{},
				Name:        item.Boardgame.Name,
				Votes:       0,
				BoardgameId: item.BoardgameId,
			}
		case "midWeight":
			result_mid[item.Boardgame.Name] = temp_res{
				Flag:        item.Boardgame.Square200,
				Email:       []string{},
				Name:        item.Boardgame.Name,
				Votes:       0,
				BoardgameId: item.BoardgameId,
			}
		case "heavyWeight":
			result_heavy[item.Boardgame.Name] = temp_res{
				Flag:        item.Boardgame.Square200,
				Email:       []string{},
				Name:        item.Boardgame.Name,
				Votes:       0,
				BoardgameId: item.BoardgameId,
			}
		}
	}

	for _, item := range participations {
		switch item.Category {
		case "partyGame":
			{
				tmp := result_party[item.Boardgame.Name]
				tmp.Email = append(tmp.Email, item.Email)
				result_party[item.Boardgame.Name] = tmp
			}
		case "midWeight":
			{
				tmp := result_mid[item.Boardgame.Name]
				tmp.Email = append(tmp.Email, item.Email)
				result_mid[item.Boardgame.Name] = tmp
			}
		case "heavyWeight":
			{
				tmp := result_heavy[item.Boardgame.Name]
				tmp.Email = append(tmp.Email, item.Email)
				result_heavy[item.Boardgame.Name] = tmp
			}
		}
	}

	var data []EurovisionVote
	rs = DB.Where("included = ? AND year = ?", true, year).Find(&data)
	if rs.Error != nil {
		return rs.Error
	}

	type temp struct {
		Party []EurovisionParticipation `json:"partyGame"`
		Mid   []EurovisionParticipation `json:"midWeight"`
		Heavy []EurovisionParticipation `json:"heavyWeight"`
	}

	votes := []int{12, 10, 8, 7, 6, 5, 4, 3, 2, 1}

	for _, vote := range data {
		var raw temp

		err = json.Unmarshal(vote.Votes, &raw)
		if err != nil {
			return err
		}

		for i, item := range raw.Party {
			tmp := result_party[item.Boardgame.Name]
			tmp.Name = item.Boardgame.Name
			tmp.Flag = item.Boardgame.Square200
			tmp.BoardgameId = item.Boardgame.Id

			if i < len(votes) && i >= 0 {
				tmp.Votes += votes[i]
			}

			result_party[item.Boardgame.Name] = tmp
		}

		for i, item := range raw.Mid {
			tmp := result_mid[item.Boardgame.Name]
			tmp.Name = item.Boardgame.Name
			tmp.Flag = item.Boardgame.Square200
			tmp.BoardgameId = item.Boardgame.Id

			if i < len(votes) && i >= 0 {
				tmp.Votes += votes[i]
			}

			result_mid[item.Boardgame.Name] = tmp
		}

		for i, item := range raw.Heavy {
			tmp := result_heavy[item.Boardgame.Name]
			tmp.Name = item.Boardgame.Name
			tmp.Flag = item.Boardgame.Square200
			tmp.BoardgameId = item.Boardgame.Id

			if i < len(votes) && i >= 0 {
				tmp.Votes += votes[i]
			}

			result_heavy[item.Boardgame.Name] = tmp
		}
	}

	final_party := []temp_res{}
	for _, item := range result_party {
		final_party = append(final_party, item)
	}

	final_mid := []temp_res{}
	for _, item := range result_mid {
		final_mid = append(final_mid, item)
	}

	final_heavy := []temp_res{}
	for _, item := range result_heavy {
		final_heavy = append(final_heavy, item)
	}

	res.Set("data", map[string]any{
		"partyGame":   final_party,
		"midWeight":   final_mid,
		"heavyWeight": final_heavy,
	})
	return nil
}

// {"flag": "224517", "name": " Brass: Birmingham", "votes": 60}
