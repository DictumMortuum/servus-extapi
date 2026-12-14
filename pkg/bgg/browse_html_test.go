package bgg

import (
	"os"
	"testing"
)

func TestParseBrowseBoardgameHTML_fixture(t *testing.T) {
	path := os.Getenv("BGG_BROWSE_HTML_FIXTURE")
	if path == "" {
		path = "/home/dimitris/https___boardgamegeek.com_browse_boardgame.html"
	}
	f, err := os.Open(path)
	if err != nil {
		t.Skip("fixture not available:", err)
	}
	defer f.Close()

	rows, err := ParseBrowseBoardgameHTML(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 100 {
		t.Fatalf("expected 100 rows, got %d", len(rows))
	}
	if rows[0].Rank != 1 || rows[0].ID != 224517 {
		t.Fatalf("unexpected first row: %+v", rows[0])
	}
	if rows[99].Rank != 100 {
		t.Fatalf("expected last rank 100, got %d", rows[99].Rank)
	}
}