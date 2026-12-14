package bgg

import "testing"

func TestParseGeeklistIDsFromHTML(t *testing.T) {
	body := `Ρίξτε ματιά https://boardgamegeek.com/geeklist/388255/dimoprasia-filon
και πάλι <a href="https://boardgamegeek.com/geeklist/388255">εδώ</a>
και άλλο https://boardgamegeek.com/geeklist/387697/foo`
	got := ParseGeeklistIDsFromHTML(body)
	if len(got) != 2 || got[0] != 388255 || got[1] != 387697 {
		t.Fatalf("unexpected %#v", got)
	}
}