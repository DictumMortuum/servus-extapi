package model

import (
	"testing"
)

func TestAverageRatingFromPaxLegacyPreload(t *testing.T) {
	payload := map[string]any{
		"stats": map[string]any{
			"average": "8.37395",
		},
		"polls": map[string]any{
			"boardgameweight": map[string]any{
				"averageweight": "4.6512",
			},
		},
	}

	avg := averageRatingFromBGGPayload(payload)
	if avg == nil || *avg < 8.37 || *avg > 8.38 {
		t.Fatalf("expected ~8.37395 average rating, got %v", avg)
	}

	weight := averageWeightFromBGGPayload(payload)
	if weight == nil || *weight < 4.65 || *weight > 4.66 {
		t.Fatalf("expected ~4.6512 weight, got %v", weight)
	}
}
