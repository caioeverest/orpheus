package domain

import "context"

type SessionRepository interface {
	CreateWithTokens(ctx context.Context, hostTokenHash, sessionToken, locale string, ownerID int64) (Session, error)
	Get(ctx context.Context, id int64) (Session, error)
	GetBySessionToken(ctx context.Context, sessionToken string) (Session, error)
	HostTokenHash(ctx context.Context, id int64) (string, error)
	End(ctx context.Context, id int64) (Session, error)
	// A zero ownerID includes sessions from all owners.
	ListSummaries(ctx context.Context, after *SessionCursor, limit int, ownerID int64) (SessionSummaryPage, error)
}

type QueueRepository interface {
	Add(ctx context.Context, item QueueItem) (QueueItem, error)
	Get(ctx context.Context, id int64) (QueueItem, error)
	ListBySession(ctx context.Context, sessionID int64) ([]QueueItem, error)
	Reorder(ctx context.Context, sessionID int64, orderedIDs []int64) error
	Remove(ctx context.Context, id int64) error
	UpdatePlayback(ctx context.Context, sessionID, id int64, status QueueStatus, score *int) error
	UpdateSinger(ctx context.Context, id int64, singer string) error
	// Only claim unowned items whose singer name matches, ignoring case.
	ClaimUnattributed(ctx context.Context, sessionID, guestID int64, singerName string) (int64, error)
}
