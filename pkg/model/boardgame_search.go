package model

import (
	"encoding/json"
	"fmt"
	"strings"
)

const boardgameBGGSearchCacheKey = "boardgame_bgg_search_results"

// BoardgameSearchTermFromFilter reads the name term used by the tools UI and react-admin filters.
func BoardgameSearchTermFromFilter(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return ""
	}
	keys := []string{
		"name@eurovisionlike",
		"name@autolike",
		"name@like",
		"name@simplelike",
		"name",
	}
	for _, key := range keys {
		v, ok := payload[key]
		if !ok {
			continue
		}
		s, ok := v.(string)
		if !ok {
			continue
		}
		s = strings.TrimSpace(s)
		if s == "" || s == "%%" {
			continue
		}
		return s
	}
	return ""
}

func paginateBoardgames(req *Map, all []Boardgame) ([]Boardgame, error) {
	limits, err := req.GetString("range")
	if err != nil {
		return all, nil
	}
	var payload []int
	if json.Unmarshal([]byte(limits), &payload) != nil || len(payload) < 2 {
		return all, nil
	}
	offset := payload[0]
	if offset < 0 {
		offset = 0
	}
	limit := payload[1] - payload[0] + 1
	if limit <= 0 {
		limit = 50
	}
	if offset >= len(all) {
		return []Boardgame{}, nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], nil
}

// BoardgameBGGSearchCacheKey is the request-scoped cache key between CountMany and GetMany.
func BoardgameBGGSearchCacheKey() string {
	return boardgameBGGSearchCacheKey
}

// CachedBoardgameBGGSearch returns BGG results stored on the request during list handling.
func CachedBoardgameBGGSearch(req *Map) ([]Boardgame, bool) {
	val, ok := req.Get(BoardgameBGGSearchCacheKey())
	if !ok {
		return nil, false
	}
	games, ok := val.([]Boardgame)
	return games, ok
}

// SetCachedBoardgameBGGSearch stores BGG list results for the second handler in the same HTTP request.
func SetCachedBoardgameBGGSearch(req *Map, games []Boardgame) {
	req.Set(BoardgameBGGSearchCacheKey(), games)
}

// PaginateBoardgameList applies range=[a,b] slicing (used for BGG fallback rows).
func PaginateBoardgameList(req *Map, all []Boardgame) ([]Boardgame, error) {
	return paginateBoardgames(req, all)
}

// BoardgameListRangeHeader formats Content-Range for react-admin.
func BoardgameListRangeHeader(req *Map, total int) (string, error) {
	limits, err := req.GetString("range")
	if err != nil || limits == "" {
		return fmt.Sprintf("0-%d/%d", max(0, total-1), total), nil
	}
	return fmt.Sprintf("%s/%d", limits, total), nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}