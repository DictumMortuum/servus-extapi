package model

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type boardgameBGGDenorm struct {
	Name        string
	Rank        sql.NullInt64
	Year        sql.NullInt64
	MinPlayers  sql.NullInt64
	MaxPlayers  sql.NullInt64
	Square200   string
	Thumb       string
	Preview     string
	Cooperative bool
	Solitaire   bool
}

func mergeBGGPayload(existing, fresh map[string]any) map[string]any {
	if existing == nil {
		return fresh
	}
	if fresh == nil {
		return existing
	}

	merged := map[string]any{}
	for k, v := range existing {
		merged[k] = v
	}
	for k, v := range fresh {
		switch k {
		case "links", "stats":
			merged[k] = mergeNestedMap(merged[k], v)
		case "images":
			merged[k] = mergeBGGImages(merged[k], v)
		case "polls":
			merged[k] = mergePolls(merged[k], v)
		default:
			merged[k] = v
		}
	}
	return merged
}

func mergePolls(existing, fresh any) any {
	em, ok1 := asStringMap(existing)
	fm, ok2 := asStringMap(fresh)
	if !ok1 {
		return fresh
	}
	if !ok2 {
		return existing
	}

	out := map[string]any{}
	for k, v := range em {
		out[k] = v
	}
	for k, v := range fm {
		// Replace weight poll wholesale so stale averageweight does not linger after API refresh.
		if k == "boardgameweight" {
			out[k] = v
			continue
		}
		out[k] = mergeNestedMap(out[k], v)
	}
	return out
}

func mergeNestedMap(existing, fresh any) any {
	em, ok1 := asStringMap(existing)
	fm, ok2 := asStringMap(fresh)
	if !ok1 {
		return fresh
	}
	if !ok2 {
		return existing
	}

	out := map[string]any{}
	for k, v := range em {
		out[k] = v
	}
	for k, v := range fm {
		out[k] = v
	}
	return out
}

func asStringMap(val any) (map[string]any, bool) {
	m, ok := val.(map[string]any)
	return m, ok
}

func imagesToAnyMap(val any) map[string]any {
	switch m := val.(type) {
	case map[string]any:
		return m
	case map[string]string:
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[k] = v
		}
		return out
	default:
		return nil
	}
}

// mergeBGGImages prefers non-empty fresh URLs so a live API fetch can fix empty column denorms.
func mergeBGGImages(existing, fresh any) any {
	em := imagesToAnyMap(existing)
	fm := imagesToAnyMap(fresh)
	if fm == nil {
		return existing
	}
	if em == nil {
		return fresh
	}
	out := map[string]any{}
	for k, v := range em {
		out[k] = v
	}
	for k, v := range fm {
		if strings.TrimSpace(stringField(fm, k)) != "" {
			out[k] = v
		}
	}
	return out
}

func imagesFromPayload(payload map[string]any) map[string]any {
	return imagesToAnyMap(payload["images"])
}

func denormFromBGGPayload(payload map[string]any) boardgameBGGDenorm {
	d := boardgameBGGDenorm{
		Name: stringField(payload, "name"),
	}

	if rank := rankFromPayload(payload); rank != nil {
		d.Rank = sql.NullInt64{Int64: *rank, Valid: true}
	}

	if year := intField(payload, "yearpublished"); year != nil {
		d.Year = sql.NullInt64{Int64: *year, Valid: true}
	}
	if min := intField(payload, "minplayers"); min != nil {
		d.MinPlayers = sql.NullInt64{Int64: *min, Valid: true}
	}
	if max := intField(payload, "maxplayers"); max != nil {
		d.MaxPlayers = sql.NullInt64{Int64: *max, Valid: true}
	}

	if images := imagesFromPayload(payload); images != nil {
		d.Square200 = imageField(images, "square200")
		d.Thumb = imageField(images, "thumbnail")
		if d.Thumb == "" {
			d.Thumb = imageField(images, "thumb")
		}
		d.Preview = imageField(images, "image")
	}
	if d.Preview == "" {
		d.Preview = stringField(payload, "preview")
	}
	if d.Square200 == "" && d.Thumb != "" {
		d.Square200 = d.Thumb
	}

	for _, mechanic := range linkNames(payload, "boardgamemechanic") {
		switch mechanic {
		case "Cooperative Game":
			d.Cooperative = true
		case "Solo / Solitaire Game":
			d.Solitaire = true
		}
	}

	return d
}

func rankFromPayload(payload map[string]any) *int64 {
	rankinfo, ok := payload["rankinfo"].([]any)
	if !ok || len(rankinfo) == 0 {
		return nil
	}
	first, ok := rankinfo[0].(map[string]any)
	if !ok {
		return nil
	}
	return intField(first, "rank")
}

func linkNames(payload map[string]any, linkType string) []string {
	links, ok := payload["links"].(map[string]any)
	if !ok {
		return nil
	}
	raw, ok := links[linkType].([]any)
	if !ok {
		return nil
	}

	names := []string{}
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if name := stringField(m, "name"); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func stringField(m map[string]any, key string) string {
	val, ok := m[key]
	if !ok || val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

func imageField(images map[string]any, key string) string {
	if images == nil {
		return ""
	}
	return stringField(images, key)
}

func intField(m map[string]any, key string) *int64 {
	raw := strings.TrimSpace(stringField(m, key))
	if raw == "" || strings.EqualFold(raw, "notranked") {
		return nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}
