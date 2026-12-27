package domain

import (
	"context"
	"errors"
	"time"
)

// ErrGuestNotFound is returned when a guest lookup matches no row.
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
	// Upsert creates or renames the guest for (sessionID, deviceUUID).
	Upsert(ctx context.Context, sessionID int64, deviceUUID, name string) (Guest, error)
	Get(ctx context.Context, id int64) (Guest, error)
	// Resolve returns the guest for (sessionID, deviceUUID), ErrGuestNotFound
	// when the device has not joined the session.
	Resolve(ctx context.Context, sessionID int64, deviceUUID string) (Guest, error)
	ListPendingItems(ctx context.Context, guestID int64) ([]QueueItem, error)
	// ListBySession returns every guest who joined the session, oldest first.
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
