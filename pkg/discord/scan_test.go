package discord

import "testing"

func TestParseChannelIDs(t *testing.T) {
	got := ParseChannelIDs(" 123 , 456,,")
	if len(got) != 2 || got[0] != "123" || got[1] != "456" {
		t.Fatalf("%#v", got)
	}
}

func TestInferEventType(t *testing.T) {
	if inferEventType("παρεάκι αύριο") != "meetup" {
		t.Fatal("meetup")
	}
	if inferEventType("dimoprasia link") != "auction" {
		t.Fatal("auction")
	}
}