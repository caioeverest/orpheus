package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/caioeverest/orpheus/internal/domain"
)

type SessionRepo struct {
	db *DB
}

func NewSessionRepo(db *DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (r *SessionRepo) Create(ctx context.Context) (domain.Session, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO sessions DEFAULT VALUES`)
	if err != nil {
		return domain.Session{}, fmt.Errorf("create session: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Session{}, fmt.Errorf("create session id: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *SessionRepo) End(ctx context.Context, id int64) (domain.Session, error) {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET ended_at = CURRENT_TIMESTAMP WHERE id = ? AND ended_at IS NULL`, id); err != nil {
		return domain.Session{}, fmt.Errorf("end session: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *SessionRepo) Reactivate(ctx context.Context, id int64) (domain.Session, error) {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET ended_at = NULL WHERE id = ?`, id); err != nil {
		return domain.Session{}, fmt.Errorf("reactivate session: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *SessionRepo) Get(ctx context.Context, id int64) (domain.Session, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, started_at, ended_at FROM sessions WHERE id = ?`, id)
	return scanSession(row)
}

func (r *SessionRepo) GetActive(ctx context.Context) (domain.Session, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, started_at, ended_at FROM sessions WHERE ended_at IS NULL ORDER BY id DESC LIMIT 1`)
	return scanSession(row)
}

func (r *SessionRepo) List(ctx context.Context) ([]domain.Session, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, started_at, ended_at FROM sessions ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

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

func scanSession(s scanner) (domain.Session, error) {
	var (
		sess  domain.Session
		ended sql.NullTime
	)
	if err := s.Scan(&sess.ID, &sess.StartedAt, &ended); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Session{}, domain.ErrSessionNotFound
		}
		return domain.Session{}, fmt.Errorf("scan session: %w", err)
	}
	if ended.Valid {
		sess.EndedAt = &ended.Time
	}
	return sess, nil
}
