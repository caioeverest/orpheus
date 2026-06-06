package domain

import (
	"context"
	"time"
)

type VideoCandidate struct {
	VideoID      string
	Title        string
	Channel      string
	ThumbnailURL string
	Duration     time.Duration
	// IsKaraoke reports whether the candidate cleared the karaoke heuristic.
	IsKaraoke bool
	// KaraokeScore is the heuristic confidence in [0,1].
	KaraokeScore float64
}

type VideoSearcher interface {
	Search(ctx context.Context, query string, limit int) ([]VideoCandidate, error)
}
