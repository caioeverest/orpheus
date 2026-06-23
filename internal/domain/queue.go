package domain

import (
	"errors"
	"time"
)

// ErrQueueItemNotFound is returned when a queue item lookup matches no row.
var ErrQueueItemNotFound = errors.New("queue item not found")

type QueueStatus string

const (
	StatusQueued  QueueStatus = "queued"
	StatusPlaying QueueStatus = "playing"
	StatusDone    QueueStatus = "done"
	StatusSkipped QueueStatus = "skipped"
)

// QueueItem is a song queued for a session, tagged with the singer's name and
// scored once sung.
type QueueItem struct {
	ID        int64
	SessionID int64
	// GuestID is the guest who queued the song, nil for host-added items or the
	// local desktop store which does not track guests.
	GuestID    *int64
	Position   int
	VideoID    string
	Title      string
	Artist     string
	ArtworkURL string
	SingerName string
	Status     QueueStatus
	// Score is nil until the song has been scored.
	Score *int
	// SungAt is nil until the song has finished playing.
	SungAt *time.Time
}
