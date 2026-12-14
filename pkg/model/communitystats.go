package model

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/DictumMortuum/servus/pkg/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CommunityStat struct {
	Id               int64          `gorm:"primaryKey" json:"id"`
	UserIdentifier   string         `json:"user_identifier" gorm:"uniqueIndex:uk_user_year"`
	BggUsername      string         `json:"bgg_username"`
	Year             int            `json:"year" gorm:"uniqueIndex:uk_user_year"`
	TotalPlays       int            `json:"total_plays"`
	TotalDurationMin int            `json:"total_duration_min"`
	UniqueGames      int            `json:"unique_games"`
	NewGames         int            `json:"new_games"`
	PlayerCounts     datatypes.JSON `gorm:"serializer:json" json:"player_counts"`
	Timeline         datatypes.JSON `gorm:"serializer:json" json:"timeline"`
	Games            datatypes.JSON `gorm:"serializer:json" json:"games"`
}

func (CommunityStat) TableName() string {
	return "tcommunitystats"
}

type communityStatGame struct {
	BggId       int64               `json:"bgg_id"`
	Name        string              `json:"name"`
	Plays       int                 `json:"plays"`
	DurationMin int                 `json:"duration_min"`
	IsNew       bool                `json:"is_new"`
	Boardgame   *communityBoardgame `json:"boardgame,omitempty"`
}

type communityBoardgame struct {
	Id          int64    `json:"id"`
	Name        string   `json:"name,omitempty"`
	Year        *int64   `json:"year,omitempty"`
	MinPlayers  *int     `json:"min_players,omitempty"`
	MaxPlayers  *int     `json:"max_players,omitempty"`
	Rank        *int64   `json:"rank,omitempty"`
	Square200   string   `json:"square200,omitempty"`
	Thumb       string   `json:"thumb,omitempty"`
	Preview     string   `json:"preview,omitempty"`
	Cooperative bool     `json:"cooperative"`
	Solitaire   bool     `json:"solitaire"`
	MinPlayTime *int     `json:"min_play_time,omitempty"`
	MaxPlayTime *int     `json:"max_play_time,omitempty"`
	PlayingTime *int     `json:"playing_time,omitempty"`
	AvgWeight   *float64 `json:"avg_weight,omitempty"`
	BggWeight     *float64 `json:"bgg_weight,omitempty"`
	BggComplexity      *float64 `json:"bgg_complexity,omitempty"`
	BggAverageRating   *float64 `json:"bgg_average_rating,omitempty"`
	BggRating          *float64 `json:"bgg_rating,omitempty"`
	BggBayesAverage    *float64 `json:"bgg_bayes_average,omitempty"`
	Categories  []string `json:"categories,omitempty"`
	Mechanics   []string `json:"mechanics,omitempty"`
}

type communityStatAPI struct {
	Id               int64               `json:"id"`
	UserIdentifier   string              `json:"user_identifier"`
	BggUsername      string              `json:"bgg_username"`
	Year             int                 `json:"year"`
	TotalPlays       int                 `json:"total_plays"`
	TotalDurationMin int                 `json:"total_duration_min"`
	UniqueGames      int                 `json:"unique_games"`
	NewGames         int                 `json:"new_games"`
	PlayerCounts     datatypes.JSON        `json:"player_counts"`
	Timeline         datatypes.JSON        `json:"timeline"`
	Games            []communityStatGame   `json:"games"`
}

type boardgameCommunityRow struct {
	Id          int64                `gorm:"column:id"`
	Name        string               `gorm:"column:name"`
	Year        int64                `gorm:"column:year"`
	MinPlayers  int                  `gorm:"column:min_players"`
	MaxPlayers  int                  `gorm:"column:max_players"`
	Square200   string               `gorm:"column:square200"`
	Thumb       string               `gorm:"column:thumb"`
	Preview     string               `gorm:"column:preview"`
	Rank        models.JsonNullInt64 `gorm:"column:rank"`
	Cooperative bool                 `gorm:"column:cooperative"`
	Solitaire   bool                 `gorm:"column:solitaire"`
	BggData     *string              `gorm:"column:bgg_data"`
}

type communityStatsSummary struct {
	Year             int            `json:"year"`
	UserCount        int            `json:"user_count"`
	TotalPlays       int            `json:"total_plays"`
	TotalDurationMin int            `json:"total_duration_min"`
	UniqueGames      int            `json:"unique_games"`
	NewGames         int            `json:"new_games"`
	PlayerCounts     map[string]int   `json:"player_counts"`
	Timeline         map[string]int   `json:"timeline"`
	TopGames         []communityStatGame `json:"top_games"`
}

func boostBggIdsFromRequest(req *Map) ([]int64, error) {
	val, ok := req.Get("boost_bgg_refresh")
	if !ok {
		return nil, nil
	}
	switch v := val.(type) {
	case []int64:
		return v, nil
	case []int:
		out := make([]int64, len(v))
		for i, id := range v {
			out[i] = int64(id)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("invalid boost_bgg_refresh")
	}
}

func parseCommunityStatYear(req *Map) (int, error) {
	yearRaw, err := req.GetString("year")
	if err != nil || yearRaw == "" {
		return 0, fmt.Errorf("year query parameter required")
	}

	year, err := strconv.Atoi(yearRaw)
	if err != nil {
		return 0, fmt.Errorf("invalid year")
	}

	return year, nil
}

func UpsertCommunityStat(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	body, err := req.GetByte("body")
	if err != nil {
		return err
	}

	var payload CommunityStat
	if err := json.Unmarshal(body, &payload); err != nil {
		return err
	}

	if payload.UserIdentifier == "" {
		return fmt.Errorf("user_identifier required")
	}
	if payload.Year == 0 {
		return fmt.Errorf("year required")
	}

	payload.Id = 0

	rs := DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_identifier"}, {Name: "year"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"bgg_username",
			"total_plays",
			"total_duration_min",
			"unique_games",
			"new_games",
			"player_counts",
			"timeline",
			"games",
		}),
	}).Create(&payload)
	if rs.Error != nil {
		return rs.Error
	}

	var saved CommunityStat
	if err := DB.Where("user_identifier = ? AND year = ?", payload.UserIdentifier, payload.Year).First(&saved).Error; err != nil {
		return err
	}

	out, trace, err := toCommunityStatAPI(DB, saved)
	if err != nil {
		return err
	}

	SetBGGRefreshTraceHeader(res, trace)
	res.Set("data", out)
	return nil
}

func ListCommunityStats(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	year, err := parseCommunityStatYear(req)
	if err != nil {
		return err
	}

	var data []CommunityStat
	if err := DB.Where("year = ?", year).Find(&data).Error; err != nil {
		return err
	}

	out, trace, err := toCommunityStatAPIList(DB, data)
	if err != nil {
		return err
	}

	SetBGGRefreshTraceHeader(res, trace)
	res.Set("data", out)
	return nil
}

func mergeStringIntMaps(dst map[string]int, raw datatypes.JSON) error {
	if len(raw) == 0 {
		return nil
	}

	var m map[string]int
	if err := json.Unmarshal(raw, &m); err != nil {
		var mf map[string]float64
		if err := json.Unmarshal(raw, &mf); err != nil {
			return err
		}
		for k, v := range mf {
			dst[k] += int(v)
		}
		return nil
	}

	for k, v := range m {
		dst[k] += v
	}
	return nil
}

func CommunityStatsSummary(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	year, err := parseCommunityStatYear(req)
	if err != nil {
		return err
	}

	var rows []CommunityStat
	if err := DB.Where("year = ?", year).Find(&rows).Error; err != nil {
		return err
	}

	summary := communityStatsSummary{
		Year:         year,
		UserCount:    len(rows),
		PlayerCounts: map[string]int{},
		Timeline:     map[string]int{},
	}

	gamesByBgg := map[int64]communityStatGame{}
	playsByBgg := map[int64]int{}

	for _, row := range rows {
		summary.TotalPlays += row.TotalPlays
		summary.TotalDurationMin += row.TotalDurationMin
		summary.UniqueGames += row.UniqueGames
		summary.NewGames += row.NewGames

		if err := mergeStringIntMaps(summary.PlayerCounts, row.PlayerCounts); err != nil {
			return err
		}
		if err := mergeStringIntMaps(summary.Timeline, row.Timeline); err != nil {
			return err
		}

		if len(row.Games) == 0 {
			continue
		}

		var games []communityStatGame
		if err := json.Unmarshal(row.Games, &games); err != nil {
			return err
		}

		for _, g := range games {
			agg, ok := gamesByBgg[g.BggId]
			if !ok {
				gamesByBgg[g.BggId] = g
				continue
			}
			agg.Plays += g.Plays
			agg.DurationMin += g.DurationMin
			if g.Name != "" {
				agg.Name = g.Name
			}
			gamesByBgg[g.BggId] = agg
			playsByBgg[g.BggId] = agg.Plays
		}
	}

	topGames := make([]communityStatGame, 0, len(gamesByBgg))
	for _, g := range gamesByBgg {
		topGames = append(topGames, g)
	}

	sort.Slice(topGames, func(i, j int) bool {
		if topGames[i].Plays == topGames[j].Plays {
			return topGames[i].DurationMin > topGames[j].DurationMin
		}
		return topGames[i].Plays > topGames[j].Plays
	})

	if len(topGames) > 50 {
		topGames = topGames[:50]
	}

	boostIds, _ := boostBggIdsFromRequest(req)
	meta, trace, err := loadCommunityBoardgameMeta(DB, bggIdsFromGames(topGames), bggIdsFromCommunityRows(rows), boostIds, playsByBgg, true)
	if err != nil {
		return err
	}
	summary.TopGames = attachCommunityBoardgameMeta(topGames, meta)

	SetBGGRefreshTraceHeader(res, trace)
	res.Set("data", summary)
	return nil
}

func parseCommunityStatGames(raw datatypes.JSON) ([]communityStatGame, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var games []communityStatGame
	if err := json.Unmarshal(raw, &games); err != nil {
		return nil, err
	}
	return games, nil
}

func bggIdsFromGames(games []communityStatGame) []int64 {
	seen := map[int64]struct{}{}
	ids := []int64{}
	for _, g := range games {
		if g.BggId == 0 {
			continue
		}
		if _, ok := seen[g.BggId]; ok {
			continue
		}
		seen[g.BggId] = struct{}{}
		ids = append(ids, g.BggId)
	}
	return ids
}

func bggIdsFromCommunityRows(rows []CommunityStat) []int64 {
	seen := map[int64]struct{}{}
	for _, row := range rows {
		games, err := parseCommunityStatGames(row.Games)
		if err != nil {
			continue
		}
		for _, id := range bggIdsFromGames(games) {
			seen[id] = struct{}{}
		}
	}
	ids := make([]int64, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// BoardgameBGGRefresher fetches and upserts BGG data when due (see tboardgame_bgg_refresh).
var BoardgameBGGRefresher func(context.Context, *gorm.DB, int64) error

// MaxBGGRefreshCandidatesPerRequest bounds how many games we inspect for live refresh.
const MaxBGGRefreshCandidatesPerRequest = 50

func refreshCommunityBoardgamesIfNeeded(db *gorm.DB, scanIds []int64, boostIds []int64, communityPlays map[int64]int, ctx context.Context) {
	RunPrioritizedLiveBGGRefresh(ctx, db, scanIds, boostIds, communityPlays, nil, MaxBGGAPIFetchesPerInboundRequest, true)
}

func loadCommunityBoardgameMeta(db *gorm.DB, enrichIds []int64, refreshScanIds []int64, boostBggIds []int64, communityPlays map[int64]int, enableLiveBGGRefresh bool) (map[int64]communityBoardgame, *BGGRefreshTrace, error) {
	out := map[int64]communityBoardgame{}
	ctx := WithInboundBGGRefreshBudget(context.Background())
	ctx, trace := WithBGGRefreshTrace(ctx)
	if len(enrichIds) == 0 {
		return out, trace, nil
	}

	if enableLiveBGGRefresh {
		scanIds := refreshScanIds
		if len(scanIds) == 0 {
			scanIds = enrichIds
		}
		refreshCommunityBoardgamesIfNeeded(db, scanIds, boostBggIds, communityPlays, ctx)
	}

	const batch = 400
	for i := 0; i < len(enrichIds); i += batch {
		end := i + batch
		if end > len(enrichIds) {
			end = len(enrichIds)
		}
		chunk := enrichIds[i:end]

		var rows []boardgameCommunityRow
		rs := db.Table("tboardgames").Select(
			"id", "name", "year", "min_players", "max_players", "square200", "thumb", "preview",
			"rank", "cooperative", "solitaire", "bgg_data",
		).Where("id IN ?", chunk).Find(&rows)
		if rs.Error != nil {
			return nil, trace, rs.Error
		}

		for _, row := range rows {
			out[row.Id] = communityBoardgameFromRow(row)
		}
	}
	return out, trace, nil
}

func communityBoardgameFromRow(row boardgameCommunityRow) communityBoardgame {
	meta := communityBoardgame{
		Id:          row.Id,
		Name:        row.Name,
		Square200:   row.Square200,
		Thumb:       row.Thumb,
		Preview:     row.Preview,
		Cooperative: row.Cooperative,
		Solitaire:   row.Solitaire,
	}
	if row.Year > 0 {
		year := row.Year
		meta.Year = &year
	}
	if row.MinPlayers > 0 {
		min := row.MinPlayers
		meta.MinPlayers = &min
	}
	if row.MaxPlayers > 0 {
		max := row.MaxPlayers
		meta.MaxPlayers = &max
	}
	if row.Rank.Valid {
		meta.Rank = &row.Rank.Int64
	}

	if row.BggData != nil && *row.BggData != "" {
		var payload map[string]any
		if err := json.Unmarshal([]byte(*row.BggData), &payload); err == nil {
			applyBGGPayloadToCommunityBoardgame(&meta, payload)
		}
	}

	return meta
}

func applyBGGPayloadToCommunityBoardgame(meta *communityBoardgame, payload map[string]any) {
	if meta.Name == "" {
		meta.Name = stringField(payload, "name")
	}
	meta.MinPlayTime = intPtrFromPayload(payload, "minplaytime")
	meta.MaxPlayTime = intPtrFromPayload(payload, "maxplaytime")
	meta.PlayingTime = intPtrFromPayload(payload, "playingtime")
	weight := averageWeightFromBGGPayload(payload)
	meta.AvgWeight = weight
	meta.BggWeight = weight
	meta.BggComplexity = weight
	avgRating := averageRatingFromBGGPayload(payload)
	meta.BggAverageRating = avgRating
	bayes := bayesAverageFromBGGPayload(payload)
	meta.BggBayesAverage = bayes
	// BGG game page headline "Rating" is the community average (/10), not bayesian.
	meta.BggRating = avgRating
	if meta.BggRating == nil {
		meta.BggRating = bayes
	}
	meta.Categories = linkNames(payload, "boardgamecategory")
	meta.Mechanics = linkNames(payload, "boardgamemechanic")
}

func intPtrFromPayload(payload map[string]any, key string) *int {
	if v := intField(payload, key); v != nil {
		n := int(*v)
		return &n
	}
	return nil
}

func floatPtrFromPayload(payload map[string]any, key string) *float64 {
	raw := strings.TrimSpace(stringField(payload, key))
	if raw == "" {
		return nil
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil
	}
	return &f
}

func averageWeightFromBGGPayload(payload map[string]any) *float64 {
	// BGG "Complexity Rating" on the site is the community weight average (scale 1–5),
	// exposed in XML API as statistics/ratings/averageweight and in legacy preload as stats.avgweight.
	candidates := []func(map[string]any) *float64{
		averageWeightFromStatistics,
		averageWeightFromLegacyStats,
		averageWeightFromPolls,
		func(p map[string]any) *float64 { return floatPtrFromPayload(p, "averageweight") },
	}
	for _, pick := range candidates {
		if w := pick(payload); w != nil {
			return w
		}
	}
	return nil
}

func averageWeightFromStatistics(payload map[string]any) *float64 {
	statistics, _ := payload["statistics"].(map[string]any)
	if statistics == nil {
		return nil
	}
	ratings, _ := statistics["ratings"].(map[string]any)
	if ratings == nil {
		return nil
	}
	return floatPtrFromAny(ratings["averageweight"])
}

func averageWeightFromLegacyStats(payload map[string]any) *float64 {
	stats, _ := payload["stats"].(map[string]any)
	if stats == nil {
		return nil
	}
	if w := floatPtrFromAny(stats["avgweight"]); w != nil {
		return w
	}
	return floatPtrFromPayload(stats, "avgweight")
}

func averageWeightFromPolls(payload map[string]any) *float64 {
	polls, _ := payload["polls"].(map[string]any)
	if polls == nil {
		return nil
	}
	bw, _ := polls["boardgameweight"].(map[string]any)
	if bw == nil {
		return nil
	}
	if w := floatPtrFromAny(bw["averageweight"]); w != nil {
		return w
	}
	return floatPtrFromPayload(bw, "averageweight")
}

func averageRatingFromBGGPayload(payload map[string]any) *float64 {
	// Prefer legacy/info stats.average (matches BGG UI); statistics.* may be missing or stale.
	candidates := []func(map[string]any) *float64{
		averageRatingFromLegacyStats,
		averageRatingFromStatistics,
		func(p map[string]any) *float64 { return floatPtrFromPayload(p, "average") },
	}
	for _, pick := range candidates {
		if v := pick(payload); v != nil {
			return v
		}
	}
	return nil
}

func averageRatingFromStatistics(payload map[string]any) *float64 {
	statistics, _ := payload["statistics"].(map[string]any)
	if statistics == nil {
		return nil
	}
	ratings, _ := statistics["ratings"].(map[string]any)
	if ratings == nil {
		return nil
	}
	return floatPtrFromAny(ratings["average"])
}

func averageRatingFromLegacyStats(payload map[string]any) *float64 {
	stats, _ := payload["stats"].(map[string]any)
	if stats == nil {
		return nil
	}
	if v := floatPtrFromAny(stats["average"]); v != nil {
		return v
	}
	return floatPtrFromPayload(stats, "average")
}

func bayesAverageFromBGGPayload(payload map[string]any) *float64 {
	stats, _ := payload["stats"].(map[string]any)
	if stats != nil {
		if v := floatPtrFromAny(stats["bayesaverage"]); v != nil {
			return v
		}
		if v := floatPtrFromPayload(stats, "bayesaverage"); v != nil {
			return v
		}
	}
	return bayesAverageFromStatistics(payload)
}

func bayesAverageFromStatistics(payload map[string]any) *float64 {
	statistics, _ := payload["statistics"].(map[string]any)
	if statistics == nil {
		return nil
	}
	ratings, _ := statistics["ratings"].(map[string]any)
	if ratings == nil {
		return nil
	}
	return floatPtrFromAny(ratings["bayesaverage"])
}

func floatPtrFromAny(val any) *float64 {
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case float64:
		return &v
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return nil
		}
		return &f
	default:
		return nil
	}
}

func attachCommunityBoardgameMeta(games []communityStatGame, meta map[int64]communityBoardgame) []communityStatGame {
	for i, g := range games {
		if m, ok := meta[g.BggId]; ok {
			mcopy := m
			games[i].Boardgame = &mcopy
		}
	}
	return games
}

func toCommunityStatAPI(db *gorm.DB, row CommunityStat) (communityStatAPI, *BGGRefreshTrace, error) {
	games, err := parseCommunityStatGames(row.Games)
	if err != nil {
		return communityStatAPI{}, nil, err
	}
	playsByBgg := map[int64]int{}
	for _, g := range games {
		playsByBgg[g.BggId] = g.Plays
	}
	meta, trace, err := loadCommunityBoardgameMeta(db, bggIdsFromGames(games), bggIdsFromGames(games), nil, playsByBgg, true)
	if err != nil {
		return communityStatAPI{}, nil, err
	}
	return communityStatAPI{
		Id:               row.Id,
		UserIdentifier:   row.UserIdentifier,
		BggUsername:      row.BggUsername,
		Year:             row.Year,
		TotalPlays:       row.TotalPlays,
		TotalDurationMin: row.TotalDurationMin,
		UniqueGames:      row.UniqueGames,
		NewGames:         row.NewGames,
		PlayerCounts:     row.PlayerCounts,
		Timeline:         row.Timeline,
		Games:            attachCommunityBoardgameMeta(games, meta),
	}, trace, nil
}

func toCommunityStatAPIList(db *gorm.DB, rows []CommunityStat) ([]communityStatAPI, *BGGRefreshTrace, error) {
	// List returns all users — thousands of distinct bgg_ids; enrich from DB only (no live BGG).
	meta, trace, err := loadCommunityBoardgameMeta(db, bggIdsFromCommunityRows(rows), nil, nil, nil, false)
	if err != nil {
		return nil, nil, err
	}

	out := make([]communityStatAPI, 0, len(rows))
	for _, row := range rows {
		games, err := parseCommunityStatGames(row.Games)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, communityStatAPI{
			Id:               row.Id,
			UserIdentifier:   row.UserIdentifier,
			BggUsername:      row.BggUsername,
			Year:             row.Year,
			TotalPlays:       row.TotalPlays,
			TotalDurationMin: row.TotalDurationMin,
			UniqueGames:      row.UniqueGames,
			NewGames:         row.NewGames,
			PlayerCounts:     row.PlayerCounts,
			Timeline:         row.Timeline,
			Games:            attachCommunityBoardgameMeta(games, meta),
		})
	}
	return out, trace, nil
}
