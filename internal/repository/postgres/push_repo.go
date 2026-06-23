package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/domain"
)

const pushColumns = `id, guest_id, endpoint, p256dh, auth, created_at`

type PushRepo struct {
	pool *pgxpool.Pool
}

var _ domain.PushSubscriptionRepository = (*PushRepo)(nil)

func NewPushRepo(pool *pgxpool.Pool) *PushRepo {
	return &PushRepo{pool: pool}
}

func (r *PushRepo) Upsert(
	ctx context.Context, sub domain.PushSubscription,
) (domain.PushSubscription, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO push_subscriptions (guest_id, endpoint, p256dh, auth)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (guest_id, endpoint)
		DO UPDATE SET p256dh = excluded.p256dh, auth = excluded.auth
		RETURNING `+pushColumns,
		sub.GuestID, sub.Endpoint, sub.P256dh, sub.Auth)
	return scanPush(row)
}

func (r *PushRepo) ListByGuest(
	ctx context.Context, guestID int64,
) ([]domain.PushSubscription, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+pushColumns+` FROM push_subscriptions WHERE guest_id = $1 ORDER BY id`,
		guestID)
	if err != nil {
		return nil, fmt.Errorf("list push subscriptions: %w", err)
	}
	defer rows.Close()

	var out []domain.PushSubscription
	for rows.Next() {
		sub, serr := scanPush(rows)
		if serr != nil {
			return nil, serr
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (r *PushRepo) DeleteByEndpoint(ctx context.Context, endpoint string) error {
	if _, err := r.pool.Exec(ctx,
		`DELETE FROM push_subscriptions WHERE endpoint = $1`, endpoint); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

func scanPush(row pgx.Row) (domain.PushSubscription, error) {
	var s domain.PushSubscription
	if err := row.Scan(
		&s.ID, &s.GuestID, &s.Endpoint, &s.P256dh, &s.Auth, &s.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PushSubscription{}, domain.ErrGuestNotFound
		}
		return domain.PushSubscription{}, fmt.Errorf("scan push subscription: %w", err)
	}
	return s, nil
}
