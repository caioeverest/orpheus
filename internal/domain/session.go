package domain

import (
	"errors"
	"time"
)

// ErrSessionNotFound is returned when a session lookup matches no row.
var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	ID        int64
	StartedAt time.Time
	EndedAt   *time.Time
}

func (s Session) Active() bool {
	return s.EndedAt == nil
}
