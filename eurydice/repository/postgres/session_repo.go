package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/domain"
)

const sessionColumns = `id, started_at, ended_at, locale, COALESCE(owner_id, 0)`

type SessionRepo struct {
	pool *pgxpool.Pool
}

var (
	_ domain.SessionRepository        = (*SessionRepo)(nil)
	_ domain.SessionSummaryRepository = (*SessionRepo)(nil)
	_ domain.CloudSessionRepository   = (*SessionRepo)(nil)
)

func NewSessionRepo(pool *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{pool: pool}
}

func (r *SessionRepo) Create(ctx context.Context) (domain.Session, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO sessions DEFAULT VALUES RETURNING `+sessionColumns)
	return scanSession(row)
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
	var hash pgtype.Text
	if err := r.pool.QueryRow(ctx,
		`SELECT host_token_hash FROM sessions WHERE id = $1`, id).Scan(&hash); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrSessionNotFound
		}
		return "", fmt.Errorf("host token hash: %w", err)
	}
	return hash.String, nil
}

func (r *SessionRepo) End(ctx context.Context, id int64) (domain.Session, error) {
	if _, err := r.pool.Exec(ctx,
		`UPDATE sessions SET ended_at = now() WHERE id = $1 AND ended_at IS NULL`, id); err != nil {
		return domain.Session{}, fmt.Errorf("end session: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *SessionRepo) Reactivate(ctx context.Context, id int64) (domain.Session, error) {
	if _, err := r.pool.Exec(ctx,
		`UPDATE sessions SET ended_at = NULL WHERE id = $1`, id); err != nil {
		return domain.Session{}, fmt.Errorf("reactivate session: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *SessionRepo) Get(ctx context.Context, id int64) (domain.Session, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+sessionColumns+` FROM sessions WHERE id = $1`, id)
	return scanSession(row)
}

func (r *SessionRepo) GetActive(ctx context.Context) (domain.Session, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+sessionColumns+` FROM sessions WHERE ended_at IS NULL ORDER BY id DESC LIMIT 1`)
	return scanSession(row)
}

func (r *SessionRepo) List(ctx context.Context) ([]domain.Session, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+sessionColumns+` FROM sessions ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var out []domain.Session
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SessionRepo) ListSummaries(
	ctx context.Context, after *domain.SessionCursor, limit int, ownerID int64,
) (domain.SessionSummaryPage, error) {
	limit = clampLimit(limit)

	var (
		cursorAt pgtype.Timestamptz
		cursorID int64
	)
	if after != nil {
		cursorAt = pgtype.Timestamptz{Time: after.StartedAt, Valid: true}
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
	defer rows.Close()

	summaries := make([]domain.SessionSummary, 0, limit+1)
	for rows.Next() {
		var (
			sum   domain.SessionSummary
			ended pgtype.Timestamptz
		)
		if err := rows.Scan(&sum.ID, &sum.StartedAt, &ended,
			&sum.SongCount, &sum.DoneCount, &sum.GuestCount, &sum.OwnerUsername); err != nil {
			return domain.SessionSummaryPage{}, fmt.Errorf("scan session summary: %w", err)
		}
		if ended.Valid {
			t := ended.Time
			sum.EndedAt = &t
		}
		summaries = append(summaries, sum)
	}
	if err := rows.Err(); err != nil {
		return domain.SessionSummaryPage{}, fmt.Errorf("iterate session summaries: %w", err)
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
	var (
		sess  domain.Session
		ended pgtype.Timestamptz
	)
	if err := row.Scan(&sess.ID, &sess.StartedAt, &ended, &sess.Locale, &sess.OwnerID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, domain.ErrSessionNotFound
		}
		return domain.Session{}, fmt.Errorf("scan session: %w", err)
	}
	if ended.Valid {
		sess.EndedAt = &ended.Time
	}
	return sess, nil
}
