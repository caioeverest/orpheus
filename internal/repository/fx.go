package repository

import (
	"context"

	"github.com/caioeverest/orpheus/internal/domain"
	"github.com/caioeverest/orpheus/internal/repository/sqlite"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"repository",
	fx.Provide(
		sqlite.NewDB,
		sqlite.NewSessionRepo,
		sqlite.NewQueueRepo,
		sqlite.NewSettingsRepo,
		func(r *sqlite.SessionRepo) domain.SessionRepository { return r },
		func(r *sqlite.QueueRepo) domain.QueueRepository { return r },
		func(r *sqlite.SettingsRepo) domain.SettingsRepository { return r },
	),
	fx.Invoke(registerLifecycle),
)

func registerLifecycle(lc fx.Lifecycle, db *sqlite.DB) {
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error { return db.Close() },
	})
}
