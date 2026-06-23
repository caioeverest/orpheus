package push

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/internal/domain"
)

var Module = fx.Module(
	"push",
	fx.Provide(
		NewSender,
		func(s *Sender) domain.UpNextPusher { return s },
	),
)
