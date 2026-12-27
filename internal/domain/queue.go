package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrQueueItemNotFound = errors.New("queue item not found")

// MaxSingers counts the lead and companions. Each receives the full score.
const MaxSingers = 5

const SingerJoin = " & "

func JoinSingers(names []string) string {
	return strings.Join(names, SingerJoin)
}

func PrimarySinger(singerName string) string {
	name, _, _ := strings.Cut(singerName, SingerJoin)
	return name
}

type QueueStatus string

const (
	StatusQueued  QueueStatus = "queued"
	StatusPlaying QueueStatus = "playing"
	StatusDone    QueueStatus = "done"
	StatusSkipped QueueStatus = "skipped"
)

type QueueItem struct {
	ID        int64
	SessionID int64
	// A host can enter a name without linking it to a guest.
	GuestID           *int64
	CompanionGuestIDs []int64
	Position          int
	VideoID           string
	Title             string
	Artist            string
	ArtworkURL        string
	SingerName        string
	Status            QueueStatus
	Score             *int
	SungAt            *time.Time
}
