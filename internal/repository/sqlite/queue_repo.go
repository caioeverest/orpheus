package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/caioeverest/orpheus/internal/domain"
)

type QueueRepo struct {
	db *DB
}

func NewQueueRepo(db *DB) *QueueRepo {
	return &QueueRepo{db: db}
}

func (r *QueueRepo) Add(ctx context.Context, item domain.QueueItem) (domain.QueueItem, error) {
	if item.Status == "" {
		item.Status = domain.StatusQueued
	}
	var nextPos int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM queue_items WHERE session_id = ?`,
		item.SessionID).Scan(&nextPos); err != nil {
		return domain.QueueItem{}, fmt.Errorf("next position: %w", err)
	}
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO queue_items
			(session_id, position, video_id, title, artist, artwork_url, singer_name, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		item.SessionID, nextPos, item.VideoID, item.Title, item.Artist,
		item.ArtworkURL, item.SingerName, string(item.Status))
	if err != nil {
		return domain.QueueItem{}, fmt.Errorf("add queue item: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.QueueItem{}, fmt.Errorf("add queue item id: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *QueueRepo) Get(ctx context.Context, id int64) (domain.QueueItem, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, session_id, position, video_id, title, artist, artwork_url,
		       singer_name, status, score, sung_at
		FROM queue_items WHERE id = ?`, id)
	return scanQueueItem(row)
}

func (r *QueueRepo) ListBySession(ctx context.Context, sessionID int64) ([]domain.QueueItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, session_id, position, video_id, title, artist, artwork_url,
		       singer_name, status, score, sung_at
		FROM queue_items WHERE session_id = ? ORDER BY position, id`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list queue: %w", err)
	}
	defer func() { _ = rows.Close() }()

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

func (r *QueueRepo) Reorder(ctx context.Context, sessionID int64, orderedIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("reorder begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for pos, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx,
			`UPDATE queue_items SET position = ? WHERE id = ? AND session_id = ?`,
			pos, id, sessionID); err != nil {
			return fmt.Errorf("reorder item %d: %w", id, err)
		}
	}
	return tx.Commit()
}

func (r *QueueRepo) Remove(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM queue_items WHERE id = ?`, id); err != nil {
		return fmt.Errorf("remove queue item: %w", err)
	}
	return nil
}

func (r *QueueRepo) SetStatus(ctx context.Context, id int64, status domain.QueueStatus) error {
	var query string
	switch status {
	case domain.StatusDone, domain.StatusSkipped:
		query = `UPDATE queue_items SET status = ?, sung_at = CURRENT_TIMESTAMP WHERE id = ?`
	default:
		query = `UPDATE queue_items SET status = ? WHERE id = ?`
	}
	if _, err := r.db.ExecContext(ctx, query, string(status), id); err != nil {
		return fmt.Errorf("set status: %w", err)
	}
	return nil
}

func (r *QueueRepo) SetScore(ctx context.Context, id int64, score int) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE queue_items SET score = ? WHERE id = ?`, score, id); err != nil {
		return fmt.Errorf("set score: %w", err)
	}
	return nil
}

func (r *QueueRepo) ResetForReplay(ctx context.Context, sessionID int64) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE queue_items SET status = 'queued', score = NULL, sung_at = NULL WHERE session_id = ?`,
		sessionID); err != nil {
		return fmt.Errorf("reset queue for replay: %w", err)
	}
	return nil
}

func scanQueueItem(s scanner) (domain.QueueItem, error) {
	var (
		item   domain.QueueItem
		status string
		score  sql.NullInt64
		sungAt sql.NullTime
	)
	if err := s.Scan(&item.ID, &item.SessionID, &item.Position, &item.VideoID,
		&item.Title, &item.Artist, &item.ArtworkURL, &item.SingerName,
		&status, &score, &sungAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.QueueItem{}, domain.ErrQueueItemNotFound
		}
		return domain.QueueItem{}, fmt.Errorf("scan queue item: %w", err)
	}
	item.Status = domain.QueueStatus(status)
	if score.Valid {
		v := int(score.Int64)
		item.Score = &v
	}
	if sungAt.Valid {
		item.SungAt = &sungAt.Time
	}
	return item, nil
}
