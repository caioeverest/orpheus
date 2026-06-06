package domain

import (
	"context"
	"time"
)

type TrackMetadata struct {
	Title      string
	Artist     string
	Album      string
	Genre      string
	Year       string
	ArtworkURL string
}

func (m TrackMetadata) Found() bool {
	return m.Title != "" || m.Artist != "" || m.Album != ""
}

type MetadataProvider interface {
	Lookup(ctx context.Context, artist, title string, want time.Duration) (TrackMetadata, error)
}
