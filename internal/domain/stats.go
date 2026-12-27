package domain

import "context"

// SystemStats is the admin dashboard's aggregate view of the deployment.
type SystemStats struct {
	Users           int64
	Admins          int64
	Sessions        int64
	ActiveSessions  int64
	Guests          int64
	Songs           int64
	SongsDone       int64
	SessionsLast7d  int64
	SongsDoneLast7d int64
	AverageScore    float64
	ScoredSongs     int64
	Daily           []DailyActivity
}

type DailyActivity struct {
	Date     string
	Sessions int64
	Songs    int64
}

type StatsRepository interface {
	Stats(ctx context.Context) (SystemStats, error)
}
