package bgg

import (
	"strings"
	"testing"
)

func TestParseBoardgameSearchXML_parsesBoardgamesOnly(t *testing.T) {
	raw := `<?xml version="1.0" encoding="utf-8"?>
<items total="3" termsofuse="https://boardgamegeek.com/xmlapi/termsofuse">
  <item type="boardgame" id="237182">
    <name type="primary" value="Root"/>
    <yearpublished value="2018" />
  </item>
  <item type="boardgameaccessory" id="999">
    <name type="primary" value="Root Organizer"/>
  </item>
  <item type="boardgame" id="10">
    <name type="alternate" value="El Grande"/>
    <name type="primary" value="El Grande"/>
  </item>
</items>`

	hits, err := ParseBoardgameSearchXML([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 {
		t.Fatalf("want 2 hits, got %d", len(hits))
	}
	if !strings.Contains(hits[0].Name, "Grande") {
		t.Fatalf("unexpected order: %#v", hits)
	}
	for _, h := range hits {
		if h.Id == 999 {
			t.Fatalf("accessory should be filtered: %#v", h)
		}
	}
}