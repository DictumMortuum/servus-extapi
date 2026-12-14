package model

import "testing"

func TestBoostPreferredOrder(t *testing.T) {
	got := boostPreferredOrder([]int64{20, 10, 30}, []int64{30, 99})
	want := []int64{30, 20, 10}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestMissingQueuePrecedesExpiredRegardlessOfPreferredOrder(t *testing.T) {
	missing := boostPreferredOrder([]int64{413246, 50}, nil)
	expired := boostPreferredOrder([]int64{10, 20}, nil)
	out := append(missing, expired...)
	if out[0] != 413246 || out[len(missing)] != 10 {
		t.Fatalf("missing before expired: %v", out)
	}
}

func TestLiveRefreshQueueMissingBeforeExpiredDespiteBoost(t *testing.T) {
	missing := boostPreferredOrder([]int64{100, 101}, []int64{200})
	expired := boostPreferredOrder([]int64{200, 201}, []int64{200})
	out := append(missing, expired...)
	if out[0] != 100 || out[1] != 101 {
		t.Fatalf("missing tier first: %v", out)
	}
	if out[2] != 200 {
		t.Fatalf("boosted expired after all missing: %v", out)
	}
}