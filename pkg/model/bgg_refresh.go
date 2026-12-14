package model

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"sort"
	"strings"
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
	rs := db.Where("boardgame_id = ?", boardgameId).Limit(1).Find(&row)
	if rs.Error != nil {
		return false, rs.Error
	}
	if rs.RowsAffected == 0 {
		return true, nil
	}

	ttl := row.TtlDays
	if ttl <= 0 {
		ttl = DefaultBGGRefreshTTLDays
	}

	return time.Now().After(row.RefreshedAt.AddDate(0, 0, ttl)), nil
}

// BoardgameBGGLiveRefreshNeeded reports whether a live BGG API fetch is worthwhile
// during community-stats enrichment. Missing bgg_data needs a fetch; if data exists
// we only refetch when a refresh row exists and TTL has expired (avoids treating
// every legacy row without tboardgame_bgg_refresh as due).
func BoardgameBGGLiveRefreshNeeded(db *gorm.DB, boardgameId int64) (bool, error) {
	data, err := bggStoredPayload(db, boardgameId)
	if err != nil {
		return false, err
	}
	if data == nil {
		return true, nil
	}

	var row BoardgameBGGRefresh
	rs := db.Where("boardgame_id = ?", boardgameId).Limit(1).Find(&row)
	if rs.Error != nil {
		return false, rs.Error
	}
	if rs.RowsAffected == 0 {
		return false, nil
	}

	ttl := row.TtlDays
	if ttl <= 0 {
		ttl = DefaultBGGRefreshTTLDays
	}
	return time.Now().After(row.RefreshedAt.AddDate(0, 0, ttl)), nil
}

// bggStoredPayload returns parsed BGG JSON when the row has usable data, else nil.
// Matches Boardgame.LoadBGGData semantics (null/empty column or empty JSON object = no data).
func bggStoredPayload(db *gorm.DB, id int64) (map[string]any, error) {
	var raw *string
	rs := db.Raw("select bgg_data from tboardgames where id = ?", id).Scan(&raw)
	if rs.Error != nil {
		return nil, rs.Error
	}
	if raw == nil {
		return nil, nil
	}
	s := strings.TrimSpace(*raw)
	if s == "" || s == "null" {
		return nil, nil
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(s), &data); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	return data, nil
}

// BggIdsPrioritizedForLiveRefresh splits ids that need a live BGG fetch into missing JSON vs TTL-expired.
// Missing always runs before expired at execution time.
func BggIdsPrioritizedForLiveRefresh(db *gorm.DB, ids []int64, boostIds []int64, communityPlays map[int64]int, preferredOrder []int64, limit int) (missing, expired []int64, err error) {
	if len(ids) == 0 || limit <= 0 {
		return nil, nil, nil
	}

	seen := map[int64]struct{}{}
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return nil, nil, nil
	}

	var existingIDs []int64
	if err := db.Table("tboardgames").Select("id").Where("id IN ?", unique).Pluck("id", &existingIDs).Error; err != nil {
		return nil, nil, err
	}
	inTable := map[int64]struct{}{}
	for _, id := range existingIDs {
		inTable[id] = struct{}{}
	}

	missingAbsent := make([]int64, 0)
	missingEmpty := make([]int64, 0)
	expired = make([]int64, 0)

	for _, id := range unique {
		need, needErr := BoardgameBGGLiveRefreshNeeded(db, id)
		if needErr != nil {
			return nil, nil, needErr
		}
		if !need {
			continue
		}
		payload, loadErr := bggStoredPayload(db, id)
		if loadErr != nil {
			return nil, nil, loadErr
		}
		if payload == nil {
			if _, ok := inTable[id]; ok {
				missingEmpty = append(missingEmpty, id)
			} else {
				missingAbsent = append(missingAbsent, id)
			}
			continue
		}
		expired = append(expired, id)
	}

	prefRank := preferredOrderRank(preferredOrder)
	sortMissing := func(slice []int64) {
		sort.Slice(slice, func(i, j int) bool {
			ri, rj := rankOrLast(prefRank, slice[i]), rankOrLast(prefRank, slice[j])
			if ri != rj {
				return ri < rj
			}
			pi, pj := communityPlays[slice[i]], communityPlays[slice[j]]
			if pi != pj {
				return pi > pj
			}
			return slice[i] < slice[j]
		})
	}
	sortExpired := func(slice []int64) {
		sort.Slice(slice, func(i, j int) bool {
			ri, rj := rankOrLast(prefRank, slice[i]), rankOrLast(prefRank, slice[j])
			if ri != rj {
				return ri < rj
			}
			pi, pj := communityPlays[slice[i]], communityPlays[slice[j]]
			if pi != pj {
				return pi > pj
			}
			return slice[i] < slice[j]
		})
	}
	sortMissing(missingAbsent)
	sortMissing(missingEmpty)
	sortExpired(expired)

	missing = append(
		boostPreferredOrder(missingAbsent, boostIds),
		boostPreferredOrder(missingEmpty, boostIds)...,
	)
	expired = boostPreferredOrder(expired, boostIds)

	combined := append(append([]int64{}, missing...), expired...)
	if len(combined) > limit {
		combined = combined[:limit]
		missingCap := len(missing)
		if missingCap > len(combined) {
			missingCap = len(combined)
		}
		missing = combined[:missingCap]
		expired = combined[missingCap:]
	}
	return missing, expired, nil
}

func preferredOrderRank(order []int64) map[int64]int {
	rank := map[int64]int{}
	for i, id := range order {
		if id == 0 {
			continue
		}
		if _, ok := rank[id]; ok {
			continue
		}
		rank[id] = i
	}
	return rank
}

type top100BoardgameRow struct {
	Id        int64
	BggData   *string `gorm:"column:bgg_data"`
	Thumb     *string
	Square200 *string `gorm:"column:square200"`
}

// loadTop100BoardgameRows uses the rank index (BETWEEN 1 AND 100); filtering is done in Go.
func loadTop100BoardgameRows(db *gorm.DB) ([]top100BoardgameRow, error) {
	var rows []top100BoardgameRow
	err := db.Table("tboardgames").
		Select("id", "bgg_data", "thumb", "square200").
		Where("rank BETWEEN ? AND ?", 1, 100).
		Order("rank").
		Find(&rows).Error
	return rows, err
}

func columnStringEmpty(p *string) bool {
	if p == nil {
		return true
	}
	s := strings.TrimSpace(*p)
	return s == ""
}

func top100RowNeedsBGGRefresh(r top100BoardgameRow) bool {
	if columnStringEmpty(r.Thumb) || columnStringEmpty(r.Square200) {
		return true
	}
	if r.BggData == nil {
		return true
	}
	s := strings.TrimSpace(*r.BggData)
	switch s {
	case "", "null", "{}":
		return true
	default:
		return false
	}
}

func filterTop100RowsNeedingRefresh(rows []top100BoardgameRow) []int64 {
	ids := make([]int64, 0, 8)
	for _, r := range rows {
		if top100RowNeedsBGGRefresh(r) {
			ids = append(ids, r.Id)
		}
	}
	return ids
}

func bggIdsStillNeedingRefresh(db *gorm.DB, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []top100BoardgameRow
	if err := db.Table("tboardgames").
		Select("id", "bgg_data", "thumb", "square200").
		Where("id IN ?", ids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return filterTop100RowsNeedingRefresh(rows), nil
}

// BggIdsTop100NeedingBGGRefresh returns ranked top-100 boardgames missing BGG JSON and/or cover images.
func BggIdsTop100NeedingBGGRefresh(db *gorm.DB) ([]int64, error) {
	rows, err := loadTop100BoardgameRows(db)
	if err != nil {
		return nil, err
	}
	return filterTop100RowsNeedingRefresh(rows), nil
}

func mergeUniqueBggIDsPreferFirst(first, second []int64) ([]int64, []int64) {
	seen := map[int64]struct{}{}
	scan := make([]int64, 0, len(first)+len(second))
	pref := make([]int64, 0, len(first)+len(second))
	add := func(ids []int64) {
		for _, id := range ids {
			if id == 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			scan = append(scan, id)
			pref = append(pref, id)
		}
	}
	add(first)
	add(second)
	return scan, pref
}

// RunPrioritizedLiveBGGRefresh fetches BGG data for up to maxFetches games from the prioritized queue.
// When includeExpired is false, only games without usable bgg_data are fetched (tier-list UX).
func RunPrioritizedLiveBGGRefresh(ctx context.Context, db *gorm.DB, scanIds []int64, boostIds []int64, communityPlays map[int64]int, preferredOrder []int64, maxFetches int, includeExpired bool) {
	if BoardgameBGGRefresher == nil || len(scanIds) == 0 {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if maxFetches <= 0 {
		maxFetches = MaxBGGAPIFetchesPerInboundRequest
	}

	missing, expired, err := BggIdsPrioritizedForLiveRefresh(db, scanIds, boostIds, communityPlays, preferredOrder, 200)
	if err != nil {
		log.Printf("bgg refresh prioritize: %v", err)
		return
	}
	queue := append(append([]int64{}, missing...), expired...)
	if len(queue) == 0 {
		return
	}
	if !includeExpired {
		expired = nil
	}

	attempts := 0
	refreshOne := func(id int64) (stop bool) {
		err := BoardgameBGGRefresher(ctx, db, id)
		if errors.Is(err, ErrBGGRefreshSkipped) {
			return true
		}
		if err != nil {
			log.Printf("bgg refresh for %d: %v", id, err)
			NoteBGGRefreshFailed(ctx, id, err.Error())
		}
		return false
	}

	for i, id := range missing {
		if attempts >= maxFetches {
			SetBGGRefreshPending(ctx, append(append([]int64{}, missing[i:]...), expired...))
			return
		}
		attempts++
		if refreshOne(id) {
			SetBGGRefreshPending(ctx, append(append([]int64{id}, missing[i+1:]...), expired...))
			return
		}
	}

	for i, id := range expired {
		if attempts >= maxFetches {
			SetBGGRefreshPending(ctx, expired[i:])
			return
		}
		attempts++
		if refreshOne(id) {
			SetBGGRefreshPending(ctx, append([]int64{id}, expired[i+1:]...))
			return
		}
	}
}

func rankOrLast(rank map[int64]int, id int64) int {
	if r, ok := rank[id]; ok {
		return r
	}
	return math.MaxInt
}

func boostPreferredOrder(ids, boostIds []int64) []int64 {
	if len(ids) == 0 || len(boostIds) == 0 {
		return ids
	}
	want := map[int64]struct{}{}
	for _, id := range ids {
		want[id] = struct{}{}
	}
	prefixed := make([]int64, 0, len(boostIds)+len(ids))
	seenBoost := map[int64]struct{}{}
	for _, id := range boostIds {
		if id == 0 {
			continue
		}
		if _, ok := seenBoost[id]; ok {
			continue
		}
		if _, ok := want[id]; !ok {
			continue
		}
		seenBoost[id] = struct{}{}
		prefixed = append(prefixed, id)
	}
	for _, id := range ids {
		if _, done := seenBoost[id]; done {
			continue
		}
		prefixed = append(prefixed, id)
	}
	return prefixed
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
