package domain

import "context"

type SessionRepository interface {
	Create(ctx context.Context) (Session, error)
	End(ctx context.Context, id int64) (Session, error)
	Get(ctx context.Context, id int64) (Session, error)
	GetActive(ctx context.Context) (Session, error)
	List(ctx context.Context) ([]Session, error)
	Reactivate(ctx context.Context, id int64) (Session, error)
}

type QueueRepository interface {
	Add(ctx context.Context, item QueueItem) (QueueItem, error)
	Get(ctx context.Context, id int64) (QueueItem, error)
	ListBySession(ctx context.Context, sessionID int64) ([]QueueItem, error)
	Reorder(ctx context.Context, sessionID int64, orderedIDs []int64) error
	Remove(ctx context.Context, id int64) error
	SetStatus(ctx context.Context, id int64, status QueueStatus) error
	SetScore(ctx context.Context, id int64, score int) error
	UpdateSinger(ctx context.Context, id int64, singer string) error
	// ResetForReplay returns every item of a session to the queued state,
	// clearing score and sung_at so the session can be played again.
	ResetForReplay(ctx context.Context, sessionID int64) error
	// ClaimUnattributed attributes every guest-less item of a session whose
	// singer name matches (case-insensitive) to guestID, returning how many
	// rows changed. Items already owned by a guest are never touched.
	ClaimUnattributed(ctx context.Context, sessionID, guestID int64, singerName string) (int64, error)
}
