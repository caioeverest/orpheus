package realtime

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/internal/domain"
)

var Module = fx.Module(
	"realtime",
	fx.Provide(
		NewHub,
		func(h *Hub) domain.Notifier { return h },
	),
)
