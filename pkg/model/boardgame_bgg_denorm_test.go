package model

import "testing"

func TestDenormFromBGGPayload_mapStringImages(t *testing.T) {
	payload := map[string]any{
		"name": "Bomb Busters",
		"images": map[string]string{
			"thumbnail": "https://example.com/thumb.jpg",
			"square200": "https://example.com/sq.jpg",
		},
	}
	d := denormFromBGGPayload(payload)
	if d.Thumb != "https://example.com/thumb.jpg" {
		t.Fatalf("thumb=%q", d.Thumb)
	}
	if d.Square200 != "https://example.com/sq.jpg" {
		t.Fatalf("square200=%q", d.Square200)
	}
}