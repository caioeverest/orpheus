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

const queueColumns = `id, session_id, guest_id, companion_guest_ids, position, video_id,
	title, artist, artwork_url, singer_name, status, score, sung_at`

type QueueRepo struct {
	pool *pgxpool.Pool
}

var _ domain.QueueRepository = (*QueueRepo)(nil)

func NewQueueRepo(pool *pgxpool.Pool) *QueueRepo {
	return &QueueRepo{pool: pool}
}

func (r *QueueRepo) Add(ctx context.Context, item domain.QueueItem) (domain.QueueItem, error) {
	if item.Status == "" {
		item.Status = domain.StatusQueued
	}
	if item.CompanionGuestIDs == nil {
		item.CompanionGuestIDs = []int64{}
	}
	row := r.pool.QueryRow(ctx, `
		INSERT INTO queue_items
			(session_id, guest_id, companion_guest_ids, position, video_id, title,
			 artist, artwork_url, singer_name, status)
		VALUES (
			$1, $2, $3,
			(SELECT COALESCE(MAX(position), -1) + 1 FROM queue_items WHERE session_id = $1),
			$4, $5, $6, $7, $8, $9)
		RETURNING `+queueColumns,
		item.SessionID, item.GuestID, item.CompanionGuestIDs, item.VideoID, item.Title,
		item.Artist, item.ArtworkURL, item.SingerName, string(item.Status))
	return scanQueueItem(row)
}

func (r *QueueRepo) Get(ctx context.Context, id int64) (domain.QueueItem, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+queueColumns+` FROM queue_items WHERE id = $1`, id)
	return scanQueueItem(row)
}

func (r *QueueRepo) ListBySession(ctx context.Context, sessionID int64) ([]domain.QueueItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+queueColumns+` FROM queue_items WHERE session_id = $1 ORDER BY position, id`,
		sessionID)
	if err != nil {
		return nil, fmt.Errorf("list queue: %w", err)
	}
	defer rows.Close()
	return collectQueueItems(rows)
}

func (r *QueueRepo) Reorder(ctx context.Context, sessionID int64, orderedIDs []int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("reorder begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for pos, id := range orderedIDs {
		if _, err := tx.Exec(ctx,
			`UPDATE queue_items SET position = $1 WHERE id = $2 AND session_id = $3`,
			pos, id, sessionID); err != nil {
			return fmt.Errorf("reorder item %d: %w", id, err)
		}
	}
	return tx.Commit(ctx)
}

func (r *QueueRepo) Remove(ctx context.Context, id int64) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM queue_items WHERE id = $1`, id); err != nil {
		return fmt.Errorf("remove queue item: %w", err)
	}
	return nil
}

func (r *QueueRepo) SetStatus(ctx context.Context, id int64, status domain.QueueStatus) error {
	var query string
	switch status {
	case domain.StatusDone, domain.StatusSkipped:
		query = `UPDATE queue_items SET status = $1, sung_at = now() WHERE id = $2`
	default:
		query = `UPDATE queue_items SET status = $1 WHERE id = $2`
	}
	if _, err := r.pool.Exec(ctx, query, string(status), id); err != nil {
		return fmt.Errorf("set status: %w", err)
	}
	return nil
}

func (r *QueueRepo) SetScore(ctx context.Context, id int64, score int) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE queue_items SET score = $1 WHERE id = $2`, score, id); err != nil {
		return fmt.Errorf("set score: %w", err)
	}
	return nil
}

func (r *QueueRepo) UpdateSinger(ctx context.Context, id int64, singer string) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE queue_items SET singer_name = $1 WHERE id = $2`, singer, id); err != nil {
		return fmt.Errorf("update singer: %w", err)
	}
	return nil
}

func (r *QueueRepo) ResetForReplay(ctx context.Context, sessionID int64) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE queue_items SET status = 'queued', score = NULL, sung_at = NULL WHERE session_id = $1`,
		sessionID); err != nil {
		return fmt.Errorf("reset queue for replay: %w", err)
	}
	return nil
}

func (r *QueueRepo) ClaimUnattributed(
	ctx context.Context, sessionID, guestID int64, singerName string,
) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE queue_items SET guest_id = $1
		WHERE session_id = $2 AND guest_id IS NULL AND lower(singer_name) = lower($3)`,
		guestID, sessionID, singerName)
	if err != nil {
		return 0, fmt.Errorf("claim unattributed items: %w", err)
	}
	return tag.RowsAffected(), nil
}

func collectQueueItems(rows pgx.Rows) ([]domain.QueueItem, error) {
	var out []domain.QueueItem
	for rows.Next() {
		item, err := scanQueueItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func scanQueueItem(row pgx.Row) (domain.QueueItem, error) {
	var (
		item       domain.QueueItem
		guestID    pgtype.Int8
		companions []int64
		status     string
		score      pgtype.Int4
		sungAt     pgtype.Timestamptz
	)
	if err := row.Scan(&item.ID, &item.SessionID, &guestID, &companions, &item.Position,
		&item.VideoID, &item.Title, &item.Artist, &item.ArtworkURL,
		&item.SingerName, &status, &score, &sungAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.QueueItem{}, domain.ErrQueueItemNotFound
		}
		return domain.QueueItem{}, fmt.Errorf("scan queue item: %w", err)
	}
	if guestID.Valid {
		v := guestID.Int64
		item.GuestID = &v
	}
	item.CompanionGuestIDs = companions
	item.Status = domain.QueueStatus(status)
	if score.Valid {
		v := int(score.Int32)
		item.Score = &v
	}
	if sungAt.Valid {
		item.SungAt = &sungAt.Time
	}
	return item, nil
}
