package postgres

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/internal/domain"
)

var Module = fx.Module(
	"repository-postgres",
	fx.Provide(
		NewSessionRepo,
		NewQueueRepo,
		NewSettingsRepo,
		NewGuestRepo,
		NewPushRepo,
		func(r *SessionRepo) domain.SessionRepository { return r },
		func(r *SessionRepo) domain.SessionSummaryRepository { return r },
		func(r *SessionRepo) domain.CloudSessionRepository { return r },
		func(r *QueueRepo) domain.QueueRepository { return r },
		func(r *SettingsRepo) domain.SettingsRepository { return r },
		func(r *GuestRepo) domain.GuestRepository { return r },
		func(r *PushRepo) domain.PushSubscriptionRepository { return r },
	),
)
