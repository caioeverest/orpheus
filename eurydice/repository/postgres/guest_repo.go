package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/domain"
)

const guestColumns = `id, session_id, device_uuid, name, created_at`

type GuestRepo struct {
	pool *pgxpool.Pool
}

var _ domain.GuestRepository = (*GuestRepo)(nil)

func NewGuestRepo(pool *pgxpool.Pool) *GuestRepo {
	return &GuestRepo{pool: pool}
}

func (r *GuestRepo) Upsert(
	ctx context.Context, sessionID int64, deviceUUID, name string,
) (domain.Guest, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO guests (session_id, device_uuid, name)
		VALUES ($1, $2, $3)
		ON CONFLICT (session_id, device_uuid) DO UPDATE SET name = excluded.name
		RETURNING `+guestColumns,
		sessionID, deviceUUID, name)
	return scanGuest(row)
}

func (r *GuestRepo) Get(ctx context.Context, id int64) (domain.Guest, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+guestColumns+` FROM guests WHERE id = $1`, id)
	return scanGuest(row)
}

func (r *GuestRepo) Resolve(
	ctx context.Context, sessionID int64, deviceUUID string,
) (domain.Guest, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+guestColumns+` FROM guests WHERE session_id = $1 AND device_uuid = $2`,
		sessionID, deviceUUID)
	return scanGuest(row)
}

func (r *GuestRepo) ListPendingItems(ctx context.Context, guestID int64) ([]domain.QueueItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+queueColumns+`
		 FROM queue_items
		 WHERE guest_id = $1 AND status = 'queued'
		 ORDER BY position, id`,
		guestID)
	if err != nil {
		return nil, fmt.Errorf("list guest pending items: %w", err)
	}
	defer rows.Close()
	return collectQueueItems(rows)
}

func (r *GuestRepo) ListBySession(ctx context.Context, sessionID int64) ([]domain.Guest, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+guestColumns+` FROM guests WHERE session_id = $1 ORDER BY id`,
		sessionID)
	if err != nil {
		return nil, fmt.Errorf("list guests: %w", err)
	}
	defer rows.Close()

	guests := make([]domain.Guest, 0)
	for rows.Next() {
		var g domain.Guest
		if err := rows.Scan(&g.ID, &g.SessionID, &g.DeviceUUID, &g.Name, &g.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan guest row: %w", err)
		}
		guests = append(guests, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate guests: %w", err)
	}
	return guests, nil
}

func scanGuest(row pgx.Row) (domain.Guest, error) {
	var g domain.Guest
	if err := row.Scan(&g.ID, &g.SessionID, &g.DeviceUUID, &g.Name, &g.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Guest{}, domain.ErrGuestNotFound
		}
		return domain.Guest{}, fmt.Errorf("scan guest: %w", err)
	}
	return g, nil
}
