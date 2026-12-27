package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/domain"
)

// StatsRepo answers the admin dashboard's aggregate queries. One round trip
// covers every counter the dashboard shows.
type StatsRepo struct {
	pool *pgxpool.Pool
}

var _ domain.StatsRepository = (*StatsRepo)(nil)

func NewStatsRepo(pool *pgxpool.Pool) *StatsRepo {
	return &StatsRepo{pool: pool}
}

func (r *StatsRepo) Stats(ctx context.Context) (domain.SystemStats, error) {
	var s domain.SystemStats
	err := r.pool.QueryRow(ctx, `
		WITH days AS (
		  SELECT (now() AT TIME ZONE 'UTC')::date - n AS day FROM generate_series(0, 29) n
		), starts AS (
		  SELECT (started_at AT TIME ZONE 'UTC')::date AS day, count(*) AS sessions
		  FROM sessions WHERE started_at >= now() - interval '720 hours' GROUP BY 1
		), performances AS (
		  SELECT (sung_at AT TIME ZONE 'UTC')::date AS day, count(*) AS songs
		  FROM queue_items WHERE status = 'done' AND sung_at >= now() - interval '720 hours' GROUP BY 1
		)
		SELECT accounts.total, accounts.admins, rooms.total, rooms.active,
		  (SELECT COUNT(*) FROM guests),
		  tracks.total, tracks.done, rooms.recent, tracks.recent, tracks.average, tracks.scored,
		  (SELECT jsonb_agg(jsonb_build_object(
		    'date', day, 'sessions', COALESCE(sessions, 0), 'songs', COALESCE(songs, 0)
		  ) ORDER BY day)
		  FROM days LEFT JOIN starts USING (day) LEFT JOIN performances USING (day))
		FROM (SELECT COUNT(*) AS total, COUNT(*) FILTER (WHERE role = 'admin') AS admins FROM users) accounts
		CROSS JOIN (
		  SELECT COUNT(*) AS total, COUNT(*) FILTER (WHERE ended_at IS NULL) AS active,
		    COUNT(*) FILTER (WHERE started_at > now() - interval '7 days') AS recent
		  FROM sessions
		) rooms
		CROSS JOIN (
		  SELECT COUNT(*) AS total, COUNT(*) FILTER (WHERE status = 'done') AS done,
		    COUNT(*) FILTER (WHERE status = 'done' AND sung_at > now() - interval '7 days') AS recent,
		    COALESCE(AVG(score) FILTER (WHERE status = 'done'), 0)::float8 AS average,
		    COUNT(score) FILTER (WHERE status = 'done') AS scored
		  FROM queue_items
		) tracks
	`).Scan(
		&s.Users, &s.Admins, &s.Sessions, &s.ActiveSessions, &s.Guests,
		&s.Songs, &s.SongsDone, &s.SessionsLast7d, &s.SongsDoneLast7d, &s.AverageScore,
		&s.ScoredSongs, &s.Daily,
	)
	if err != nil {
		return domain.SystemStats{}, fmt.Errorf("system stats: %w", err)
	}
	return s, nil
}
