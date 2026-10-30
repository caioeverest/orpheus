package domain

import (
	"errors"
	"strings"
	"time"
)

// ErrQueueItemNotFound is returned when a queue item lookup matches no row.
var ErrQueueItemNotFound = errors.New("queue item not found")

// MaxSingers caps how many guests may share one song; every one of them is
// credited the full score.
const MaxSingers = 5

// SingerJoin separates the singers listed in a queue item's display name.
const SingerJoin = " & "

// JoinSingers renders a song's singers as the single display string stored in
// QueueItem.SingerName.
func JoinSingers(names []string) string {
	return strings.Join(names, SingerJoin)
}

// PrimarySinger returns the first singer of a display name; guest names
// containing the separator are the one case it cannot split correctly.
func PrimarySinger(singerName string) string {
	if i := strings.Index(singerName, SingerJoin); i >= 0 {
		return singerName[:i]
	}
	return singerName
}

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
	GuestID *int64
	// CompanionGuestIDs are the additional singers sharing the song, in
	// performance order and without duplicates. Empty for a solo performance;
	// never more than MaxSingers-1 entries.
	CompanionGuestIDs []int64
	Position          int
	VideoID           string
	Title             string
	Artist            string
	ArtworkURL        string
	SingerName        string
	Status            QueueStatus
	// Score is nil until the song has been scored.
	Score *int
	// SungAt is nil until the song has finished playing.
	SungAt *time.Time
}
