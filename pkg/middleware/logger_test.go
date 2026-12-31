package middleware

import "testing"

func TestIsProbePath(t *testing.T) {
	skip := []string{
		"/liveness",
		"/readiness",
		"/version",
		"/rest/version",
		"/player/version",
		"/boardgames/version",
		"/prices/version",
		"/auth/version",
		"/healthz",
		"/readyz",
		"/livez",
	}
	for _, path := range skip {
		if !isProbePath(path) {
			t.Errorf("expected %q to be skipped", path)
		}
	}

	keep := []string{
		"/metrics",
		"/rest/players",
		"/player/all",
		"/boardgames/all",
		"/prices/prices",
		"/auth/sessioninfo",
	}
	for _, path := range keep {
		if isProbePath(path) {
			t.Errorf("expected %q to be logged", path)
		}
	}
}
