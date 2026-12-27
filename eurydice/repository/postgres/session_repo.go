package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/domain"
)

const sessionColumns = `id, started_at, ended_at, locale, COALESCE(owner_id, 0)`

type SessionRepo struct {
	pool *pgxpool.Pool
}

var _ domain.SessionRepository = (*SessionRepo)(nil)

func NewSessionRepo(pool *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{pool: pool}
}

func (r *SessionRepo) CreateWithTokens(
	ctx context.Context, hostTokenHash, sessionToken, locale string, ownerID int64,
) (domain.Session, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO sessions (host_token_hash, session_token, locale, owner_id)
		 VALUES ($1, $2, $3, NULLIF($4, 0)) RETURNING `+sessionColumns,
		hostTokenHash, sessionToken, locale, ownerID)
	return scanSession(row)
}

func (r *SessionRepo) GetBySessionToken(
	ctx context.Context, sessionToken string,
) (domain.Session, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+sessionColumns+` FROM sessions WHERE session_token = $1`, sessionToken)
	return scanSession(row)
}

func (r *SessionRepo) HostTokenHash(ctx context.Context, id int64) (string, error) {
	var hash string
	if err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(host_token_hash, '') FROM sessions WHERE id = $1`, id).Scan(&hash); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrSessionNotFound
		}
		return "", fmt.Errorf("host token hash: %w", err)
	}
	return hash, nil
}

func (r *SessionRepo) End(ctx context.Context, id int64) (domain.Session, error) {
	if _, err := r.pool.Exec(ctx,
		`UPDATE sessions SET ended_at = now() WHERE id = $1 AND ended_at IS NULL`, id); err != nil {
		return domain.Session{}, fmt.Errorf("end session: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *SessionRepo) Get(ctx context.Context, id int64) (domain.Session, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+sessionColumns+` FROM sessions WHERE id = $1`, id)
	return scanSession(row)
}

func (r *SessionRepo) ListSummaries(
	ctx context.Context, after *domain.SessionCursor, limit int, ownerID int64,
) (domain.SessionSummaryPage, error) {
	limit = clampLimit(limit)

	var (
		cursorAt *time.Time
		cursorID int64
	)
	if after != nil {
		cursorAt = &after.StartedAt
		cursorID = after.ID
	}

	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.started_at, s.ended_at,
		       COUNT(DISTINCT q.id) AS song_count,
		       COUNT(DISTINCT q.id) FILTER (WHERE q.status = 'done') AS done_count,
		       COUNT(DISTINCT g.id) AS guest_count,
		       COALESCE(u.username, '') AS owner_username
		FROM sessions s
		LEFT JOIN queue_items q ON q.session_id = s.id
		LEFT JOIN guests g ON g.session_id = s.id
		LEFT JOIN users u ON u.id = s.owner_id
		WHERE ($1::timestamptz IS NULL OR (s.started_at, s.id) < ($1, $2))
		  AND ($4 = 0 OR s.owner_id = $4)
		GROUP BY s.id, u.username
		ORDER BY s.started_at DESC, s.id DESC
		LIMIT $3`,
		cursorAt, cursorID, limit+1, ownerID)
	if err != nil {
		return domain.SessionSummaryPage{}, fmt.Errorf("list session summaries: %w", err)
	}
	summaries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.SessionSummary, error) {
		var sum domain.SessionSummary
		scanErr := row.Scan(&sum.ID, &sum.StartedAt, &sum.EndedAt,
			&sum.SongCount, &sum.DoneCount, &sum.GuestCount, &sum.OwnerUsername)
		return sum, scanErr
	})
	if err != nil {
		return domain.SessionSummaryPage{}, fmt.Errorf("read session summaries: %w", err)
	}

	page := domain.SessionSummaryPage{Summaries: summaries}
	if len(summaries) > limit {
		last := summaries[limit-1]
		page.Summaries = summaries[:limit]
		page.Next = &domain.SessionCursor{StartedAt: last.StartedAt, ID: last.ID}
	}
	return page, nil
}

func scanSession(row pgx.Row) (domain.Session, error) {
	var sess domain.Session
	if err := row.Scan(&sess.ID, &sess.StartedAt, &sess.EndedAt, &sess.Locale, &sess.OwnerID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, domain.ErrSessionNotFound
		}
		return domain.Session{}, fmt.Errorf("scan session: %w", err)
	}
	return sess, nil
}
