package model

import (
	"testing"
)

func TestMergeBGGPayloadPreservesLegacyFields(t *testing.T) {
	existing := map[string]any{
		"description": "legacy html preload field",
		"name":        "Old Name",
		"links": map[string]any{
			"boardgamecategory": []any{map[string]any{"name": "Extra", "objectid": "1"}},
		},
	}
	fresh := map[string]any{
		"name":          "New Name",
		"yearpublished": "2018",
		"links": map[string]any{
			"boardgamemechanic": []any{map[string]any{"name": "Hand Management", "objectid": "2040"}},
		},
	}

	merged := mergeBGGPayload(existing, fresh)
	if merged["description"] != "legacy html preload field" {
		t.Fatalf("expected legacy description to remain")
	}
	if merged["name"] != "New Name" {
		t.Fatalf("expected fresh name to win")
	}
	links, _ := merged["links"].(map[string]any)
	if links["boardgamecategory"] == nil {
		t.Fatalf("expected legacy category links to remain after merge")
	}

	d := denormFromBGGPayload(merged)
	if d.Name != "New Name" {
		t.Fatalf("unexpected denorm name: %s", d.Name)
	}
	if d.Year.Int64 != 2018 {
		t.Fatalf("unexpected year: %d", d.Year.Int64)
	}
}

func TestDenormCooperativeFlags(t *testing.T) {
	payload := map[string]any{
		"links": map[string]any{
			"boardgamemechanic": []any{
				map[string]any{"name": "Cooperative Game"},
				map[string]any{"name": "Solo / Solitaire Game"},
			},
		},
	}
	d := denormFromBGGPayload(payload)
	if !d.Cooperative || !d.Solitaire {
		t.Fatalf("expected cooperative and solitaire flags")
	}
}
