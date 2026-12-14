package model

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestBggIdsPrioritized_missingBeforeExpired(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE tboardgames (id INTEGER PRIMARY KEY, bgg_data TEXT)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE tboardgame_bgg_refresh (boardgame_id INTEGER PRIMARY KEY, refreshed_at DATETIME, ttl_days INTEGER)`).Error; err != nil {
		t.Fatal(err)
	}

	// 521 / 2651 have real JSON; 413246 has placeholder "null" (legacy row) — must count as missing, not expired.
	db.Exec(`INSERT INTO tboardgames (id, bgg_data) VALUES (521, '{"name":"A"}')`)
	db.Exec(`INSERT INTO tboardgames (id, bgg_data) VALUES (2651, '{"name":"B"}')`)
	db.Exec(`INSERT INTO tboardgames (id, bgg_data) VALUES (413246, 'null')`)
	old := time.Now().AddDate(0, 0, -90)
	db.Exec(`INSERT INTO tboardgame_bgg_refresh (boardgame_id, refreshed_at, ttl_days) VALUES (521, ?, 60)`, old)
	db.Exec(`INSERT INTO tboardgame_bgg_refresh (boardgame_id, refreshed_at, ttl_days) VALUES (2651, ?, 60)`, old)

	pref := []int64{413246, 521, 2651}
	missing, expired, err := BggIdsPrioritizedForLiveRefresh(db, []int64{521, 2651, 413246}, nil, nil, pref, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || missing[0] != 413246 {
		t.Fatalf("missing=%v want [413246]", missing)
	}
	if len(expired) != 2 || expired[0] != 521 || expired[1] != 2651 {
		t.Fatalf("expired=%v want [521 2651]", expired)
	}
}

func TestBggIdsPrioritized_absentBeforeLowIdEmpty(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE tboardgames (id INTEGER PRIMARY KEY, bgg_data TEXT)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE tboardgame_bgg_refresh (boardgame_id INTEGER PRIMARY KEY, refreshed_at DATETIME, ttl_days INTEGER)`).Error; err != nil {
		t.Fatal(err)
	}

	db.Exec(`INSERT INTO tboardgames (id, bgg_data) VALUES (3076, '')`)
	// 413446 not in table
	pref := []int64{413446, 3076}
	missing, expired, err := BggIdsPrioritizedForLiveRefresh(db, []int64{3076, 413446}, nil, nil, pref, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(expired) != 0 {
		t.Fatalf("expired=%v", expired)
	}
	if len(missing) != 2 || missing[0] != 413446 {
		t.Fatalf("missing=%v want [413446 3076]", missing)
	}
}

func TestBggIdsPrioritized_withDataNotQueued(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE tboardgames (id INTEGER PRIMARY KEY, bgg_data TEXT)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE tboardgame_bgg_refresh (boardgame_id INTEGER PRIMARY KEY, refreshed_at DATETIME, ttl_days INTEGER)`).Error; err != nil {
		t.Fatal(err)
	}
	db.Exec(`INSERT INTO tboardgames (id, bgg_data) VALUES (3076, '{"name":"X"}')`)
	db.Exec(`INSERT INTO tboardgames (id, bgg_data) VALUES (28720, '{"name":"Y"}')`)
	missing, expired, err := BggIdsPrioritizedForLiveRefresh(db, []int64{3076, 28720}, nil, nil, nil, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(expired) != 0 || len(missing) != 0 {
		t.Fatalf("queue missing=%v expired=%v want both empty", missing, expired)
	}
}