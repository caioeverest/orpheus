// Package serverdb provides the Postgres connection pool used by the cloud
// server, wired through fx with a ping-on-boot health gate.
package serverdb

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/serverconfig"
)

func NewPool(lc fx.Lifecycle, cfg serverconfig.Config, log *zap.Logger) (*pgxpool.Pool, error) {
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("creating pgx pool: %w", ErrMissingDatabaseURL)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("creating pgx pool: %w", err)
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if pingErr := pool.Ping(ctx); pingErr != nil {
				return fmt.Errorf("pinging postgres: %w", pingErr)
			}
			log.Info("postgres connected")
			return nil
		},
		OnStop: func(context.Context) error {
			pool.Close()
			return nil
		},
	})

	return pool, nil
}
