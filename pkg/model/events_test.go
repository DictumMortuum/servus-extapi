package model

import (
	"testing"
	"time"
)

func TestValidateEvent_requiresTitleAndStartsAt(t *testing.T) {
	err := validateEvent(Event{EventType: "meetup", Status: "scheduled", Format: "online"})
	if err == nil {
		t.Fatal("expected error")
	}

	start := time.Date(2026, 11, 1, 19, 0, 0, 0, time.UTC)
	err = validateEvent(Event{
		EventType: "meetup",
		Status:    "scheduled",
		Format:    "online",
		Title:     "Παρεάκι",
		StartsAt:  start,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateEvent_auctionRequiresGeeklist(t *testing.T) {
	start := time.Now().UTC()
	err := validateEvent(Event{
		EventType: "auction",
		Status:    "scheduled",
		Format:    "online",
		Title:     "Δημοπρασία",
		StartsAt:  start,
	})
	if err == nil {
		t.Fatal("expected bgg_geeklist_id error")
	}

	id := int64(123)
	err = validateEvent(Event{
		EventType:     "auction",
		Status:        "scheduled",
		Format:        "online",
		Title:         "Δημοπρασία",
		StartsAt:      start,
		BggGeeklistId: &id,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateEvent_endsAfterStart(t *testing.T) {
	start := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	err := validateEvent(Event{
		EventType: "tournament",
		Status:    "scheduled",
		Format:    "in_person",
		Title:     "Swiss",
		StartsAt:  start,
		EndsAt:    &end,
	})
	if err == nil {
		t.Fatal("expected ends_at error")
	}
}

func TestValidateEvent_acceptsDraft(t *testing.T) {
	start := time.Now().UTC()
	err := validateEvent(Event{
		EventType: "meetup",
		Status:    "draft",
		Format:    "online",
		Title:     "Προσχέδιο",
		StartsAt:  start,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestParseEventTypesFilter(t *testing.T) {
	got := parseEventTypesFilter(" auction,meetup,bogus, ")
	if len(got) != 2 || got[0] != "auction" || got[1] != "meetup" {
		t.Fatalf("unexpected: %#v", got)
	}
}