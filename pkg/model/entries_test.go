package model

import (
	"encoding/json"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openEntriesTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&Entry{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	return db
}

func TestEntryCRUD(t *testing.T) {
	db := openEntriesTestDB(t)
	var m Entry

	// Reject missing tool
	if _, err := m.Create(db, []byte(`{"content":"no tool"}`)); err == nil {
		t.Fatalf("expected error when tool is missing")
	}

	// Create confession with metadata
	createdAny, err := m.Create(db, []byte(`{
		"tool": "confessions",
		"user_identifier": "user@example.com",
		"content": "Έκλεψα σε μια ζαριά στο Catan και είπα ότι έφερα 7.",
		"data": {
			"boardgame_id": 13,
			"boardgame_name": "Catan",
			"is_anonymous": true
		}
	}`))
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	created := createdAny.(Entry)
	if created.Id == 0 {
		t.Fatalf("expected non-zero id")
	}
	if created.Tool != "confessions" {
		t.Fatalf("expected tool confessions, got %q", created.Tool)
	}
	if created.UserIdentifier == nil || *created.UserIdentifier != "user@example.com" {
		t.Fatalf("unexpected user_identifier: %v", created.UserIdentifier)
	}

	// Create anonymous entry with default empty JSON data
	anonAny, err := m.Create(db, []byte(`{
		"tool": "notes",
		"user_identifier": "   ",
		"content": "Anonymous note"
	}`))
	if err != nil {
		t.Fatalf("create anonymous entry: %v", err)
	}
	anon := anonAny.(Entry)
	if anon.UserIdentifier != nil {
		t.Fatalf("expected nil user_identifier for blank string, got %q", *anon.UserIdentifier)
	}
	if string(anon.Data) != "{}" {
		t.Fatalf("expected default {} data, got %q", string(anon.Data))
	}

	// Filter by tool
	listAny, err := m.List(db, func(d *gorm.DB) *gorm.DB {
		return d.Where("tool", "confessions")
	})
	if err != nil {
		t.Fatalf("list entries: %v", err)
	}
	list := listAny.([]Entry)
	if len(list) != 1 || list[0].Id != created.Id {
		t.Fatalf("expected 1 confession entry, got %d", len(list))
	}

	// Verify data round-trips as JSON object
	var meta map[string]any
	if err := json.Unmarshal(list[0].Data, &meta); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	if meta["boardgame_name"] != "Catan" {
		t.Fatalf("expected boardgame_name Catan, got %v", meta["boardgame_name"])
	}

	// Get by ID
	gotAny, err := m.Get(db, created.Id)
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	if gotAny.(Entry).Id != created.Id {
		t.Fatalf("get returned wrong id")
	}

	// Delete
	if _, err := m.Delete(db, created.Id); err != nil {
		t.Fatalf("delete entry: %v", err)
	}
	if _, err := m.Get(db, created.Id); err == nil {
		t.Fatalf("expected error after delete")
	}
}
