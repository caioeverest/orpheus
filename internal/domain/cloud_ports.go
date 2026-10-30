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

// SessionSummary is a session row with rollup counts for the host's session
// list.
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

// SessionSummaryPage is one page of summaries plus the cursor to fetch the
// next page, nil when the last page was returned.
type SessionSummaryPage struct {
	Summaries []SessionSummary
	Next      *SessionCursor
}

type SessionSummaryRepository interface {
	// ListSummaries returns up to limit summaries after the given cursor,
	// newest first, using keyset pagination (never OFFSET). A non-zero ownerID
	// scopes the page to that owner; zero returns every owner's sessions.
	ListSummaries(ctx context.Context, after *SessionCursor, limit int, ownerID int64) (SessionSummaryPage, error)
}

// CloudSessionRepository carries the token-aware session operations the cloud
// server needs but the local desktop store does not.
type CloudSessionRepository interface {
	// CreateWithTokens persists a new session with a hashed host token and an
	// opaque (lookup-key) session token, owned by ownerID (0 = unowned).
	CreateWithTokens(ctx context.Context, hostTokenHash, sessionToken, locale string, ownerID int64) (Session, error)
	// GetBySessionToken resolves a session from its opaque session token.
	GetBySessionToken(ctx context.Context, sessionToken string) (Session, error)
	// HostTokenHash returns the stored host token hash for a session.
	HostTokenHash(ctx context.Context, id int64) (string, error)
}
