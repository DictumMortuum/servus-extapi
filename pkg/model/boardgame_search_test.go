package model

import "testing"

func TestBoardgameSearchTermFromFilter(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`{"name@eurovisionlike":"wingspan"}`, "wingspan"},
		{`{"name@autolike":"catan"}`, "catan"},
		{`{"email":"x"}`, ""},
	}
	for _, tc := range cases {
		if got := BoardgameSearchTermFromFilter(tc.raw); got != tc.want {
			t.Fatalf("filter %q: want %q, got %q", tc.raw, tc.want, got)
		}
	}
}