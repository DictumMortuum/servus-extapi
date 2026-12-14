package model

import "errors"

// ErrBGGRefreshSkipped is returned when a live BGG fetch was not performed (rate/budget).
var ErrBGGRefreshSkipped = errors.New("bgg refresh skipped")
