package domain

import (
	"context"
	"errors"
	"time"
)

var ErrGuestNotFound = errors.New("guest not found")

// ErrGuestNameTaken is returned when another guest in the same session already
// uses that name. Names must stay distinguishable on the scoreboard.
var ErrGuestNameTaken = errors.New("guest name taken")

// Guest is an anonymous party-goer identified by a per-device UUID, scoped to a
// single session.
type Guest struct {
	ID         int64
	SessionID  int64
	DeviceUUID string
	Name       string
	CreatedAt  time.Time
}

type GuestRepository interface {
	Upsert(ctx context.Context, sessionID int64, deviceUUID, name string) (Guest, error)
	Get(ctx context.Context, sessionID, id int64) (Guest, error)
	// Resolve returns the guest for (sessionID, deviceUUID), ErrGuestNotFound
	// when the device has not joined the session.
	Resolve(ctx context.Context, sessionID int64, deviceUUID string) (Guest, error)
	// ListBySession returns guests in joining order.
	ListBySession(ctx context.Context, sessionID int64) ([]Guest, error)
}

type SessionSummary struct {
	Session
	SongCount  int
	DoneCount  int
	GuestCount int
	// OwnerUsername is the owning user's name, empty for unowned sessions.
	OwnerUsername string
}

// SessionCursor is the keyset position for paging session summaries by
// (started_at DESC, id DESC).
type SessionCursor struct {
	StartedAt time.Time
	ID        int64
}

type SessionSummaryPage struct {
	Summaries []SessionSummary
	Next      *SessionCursor
}
