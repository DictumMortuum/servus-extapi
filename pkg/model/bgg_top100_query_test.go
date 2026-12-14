package model

import "testing"

func TestTop100RowNeedsBGGRefresh(t *testing.T) {
	thumb := "https://x/thumb.jpg"
	sq := "https://x/sq.jpg"
	json := `{"name":"x"}`
	if top100RowNeedsBGGRefresh(top100BoardgameRow{Id: 1, BggData: &json, Thumb: &thumb, Square200: &sq}) {
		t.Fatal("expected complete row not to need refresh")
	}
	if !top100RowNeedsBGGRefresh(top100BoardgameRow{Id: 2, BggData: &json, Thumb: nil, Square200: &sq}) {
		t.Fatal("expected missing thumb to need refresh")
	}
	null := "null"
	if !top100RowNeedsBGGRefresh(top100BoardgameRow{Id: 3, BggData: &null, Thumb: &thumb, Square200: &sq}) {
		t.Fatal("expected null bgg_data to need refresh")
	}
}