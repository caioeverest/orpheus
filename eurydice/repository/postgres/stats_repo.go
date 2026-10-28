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
		SELECT
		  (SELECT COUNT(*) FROM users),
		  (SELECT COUNT(*) FROM users WHERE role = 'admin'),
		  (SELECT COUNT(*) FROM sessions),
		  (SELECT COUNT(*) FROM sessions WHERE ended_at IS NULL),
		  (SELECT COUNT(*) FROM guests),
		  (SELECT COUNT(*) FROM queue_items),
		  (SELECT COUNT(*) FROM queue_items WHERE status = 'done'),
		  (SELECT COUNT(*) FROM sessions WHERE started_at > now() - interval '7 days'),
		  (SELECT COUNT(*) FROM queue_items WHERE sung_at > now() - interval '7 days'),
		  (SELECT COALESCE(AVG(score), 0)::float8 FROM queue_items WHERE score IS NOT NULL)
	`).Scan(
		&s.Users, &s.Admins, &s.Sessions, &s.ActiveSessions, &s.Guests,
		&s.Songs, &s.SongsDone, &s.SessionsLast7d, &s.SongsDoneLast7d, &s.AverageScore,
	)
	if err != nil {
		return domain.SystemStats{}, fmt.Errorf("system stats: %w", err)
	}
	return s, nil
}
