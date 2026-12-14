package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TierList struct {
	Id             int64          `gorm:"primaryKey" json:"id"`
	UserIdentifier string         `json:"user_identifier" gorm:"uniqueIndex:uk_tierlists_user_identifier"`
	Name           string         `json:"name"`
	Tiers          datatypes.JSON `gorm:"serializer:json" json:"tiers"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (TierList) TableName() string {
	return "ttierlists"
}

func bggIdsFromTierListTiersOrdered(raw datatypes.JSON) ([]int64, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var tiers map[string][]int64
	if err := json.Unmarshal(raw, &tiers); err != nil {
		return nil, err
	}
	tierNums := make([]int, 0, len(tiers))
	for k := range tiers {
		n, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		tierNums = append(tierNums, n)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(tierNums)))

	seen := map[int64]struct{}{}
	out := make([]int64, 0)
	for _, n := range tierNums {
		for _, id := range tiers[strconv.Itoa(n)] {
			if id == 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out, nil
}

func refreshTierListBoardgamesIfNeeded(req *Map, db *gorm.DB, tiers datatypes.JSON) *BGGRefreshTrace {
	ordered, err := bggIdsFromTierListTiersOrdered(tiers)
	if err != nil {
		return nil
	}
	topMissing, err := BggIdsTop100NeedingBGGRefresh(db)
	if err != nil {
		log.Printf("tierlist: top-100 bgg refresh candidates: %v", err)
		topMissing = nil
	}
	if len(topMissing) > 0 {
		for _, id := range topMissing {
			if ok, err := RepairBoardgameBGGDenorm(db, id); err != nil {
				log.Printf("tierlist: denorm repair %d: %v", id, err)
			} else if ok {
				log.Printf("tierlist: denorm repair applied id=%d", id)
			}
		}
		topMissing, err = bggIdsStillNeedingRefresh(db, topMissing)
		if err != nil {
			log.Printf("tierlist: top-100 bgg recheck: %v", err)
			topMissing = nil
		}
	}
	scanIds, preferred := mergeUniqueBggIDsPreferFirst(topMissing, ordered)
	if len(scanIds) == 0 {
		return nil
	}
	boostIds, _ := boostBggIdsFromRequest(req)
	ctx := WithInboundBGGRefreshBudgetLimit(context.Background(), MaxBGGAPIFetchesPerTierListRequest)
	ctx, trace := WithBGGRefreshTrace(ctx)
	RunPrioritizedLiveBGGRefresh(ctx, db, scanIds, boostIds, nil, preferred, MaxBGGAPIFetchesPerTierListRequest, false)
	return trace
}

func validateTierListTiers(raw datatypes.JSON) error {
	if len(raw) == 0 {
		return fmt.Errorf("tiers required")
	}
	var tiers map[string][]int64
	if err := json.Unmarshal(raw, &tiers); err != nil {
		return fmt.Errorf("invalid tiers")
	}
	return nil
}

func UpsertTierList(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	body, err := req.GetByte("body")
	if err != nil {
		return err
	}

	var payload TierList
	if err := json.Unmarshal(body, &payload); err != nil {
		return err
	}

	if payload.UserIdentifier == "" {
		return fmt.Errorf("user_identifier required")
	}
	if err := validateTierListTiers(payload.Tiers); err != nil {
		return err
	}

	now := time.Now().UTC()
	payload.Id = 0
	payload.UpdatedAt = now

	var existing TierList
	findErr := DB.Where("user_identifier = ?", payload.UserIdentifier).First(&existing).Error
	if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return findErr
	}
	if errors.Is(findErr, gorm.ErrRecordNotFound) {
		payload.CreatedAt = now
	} else {
		payload.CreatedAt = existing.CreatedAt
	}

	rs := DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_identifier"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"name",
			"tiers",
			"updated_at",
		}),
	}).Create(&payload)
	if rs.Error != nil {
		return rs.Error
	}

	var saved TierList
	if err := DB.Where("user_identifier = ?", payload.UserIdentifier).First(&saved).Error; err != nil {
		return err
	}

	res.Set("data", saved)
	return nil
}

func ListTierLists(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	userIdentifier, _ := req.GetString("user_identifier")
	if userIdentifier != "" {
		var row TierList
		if err := DB.Where("user_identifier = ?", userIdentifier).First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				res.Headers["http-status"] = "404"
				return nil
			}
			return err
		}
		if trace := refreshTierListBoardgamesIfNeeded(req, DB, row.Tiers); trace != nil {
			SetBGGRefreshTraceHeader(res, trace)
		}
		res.Set("data", row)
		return nil
	}

	var rows []TierList
	if err := DB.Order("updated_at DESC").Find(&rows).Error; err != nil {
		return err
	}

	res.Set("data", rows)
	return nil
}

func DeleteTierList(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	id, err := req.GetInt64("id")
	if err != nil {
		return fmt.Errorf("invalid id")
	}

	var row TierList
	if err := DB.First(&row, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			res.Headers["http-status"] = "404"
			return nil
		}
		return err
	}

	if err := DB.Delete(&TierList{}, id).Error; err != nil {
		return err
	}

	res.Set("data", row)
	return nil
}