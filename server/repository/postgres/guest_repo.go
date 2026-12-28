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

func (r *GuestRepo) Get(ctx context.Context, sessionID, id int64) (domain.Guest, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+guestColumns+` FROM guests WHERE session_id = $1 AND id = $2`, sessionID, id)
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

func (r *GuestRepo) ListBySession(ctx context.Context, sessionID int64) ([]domain.Guest, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+guestColumns+` FROM guests WHERE session_id = $1 ORDER BY id`,
		sessionID)
	if err != nil {
		return nil, fmt.Errorf("list guests: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Guest, error) {
		return scanGuest(row)
	})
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
