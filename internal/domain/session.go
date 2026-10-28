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
	// Locale is the host's UI language (e.g. "en", "pt-BR") captured at session
	// creation so the guest invite pages render in the same language.
	Locale string
	// OwnerID is the creating user's id; 0 for sessions predating user accounts.
	OwnerID int64
}

func (s Session) Active() bool {
	return s.EndedAt == nil
}
