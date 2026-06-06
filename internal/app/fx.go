package app

import (
	"github.com/caioeverest/orpheus/internal/domain"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"app",
	fx.Provide(
		NewApp,
		NewWailsNotifier,
		func(n *WailsNotifier) domain.Notifier { return n },
	),
)
