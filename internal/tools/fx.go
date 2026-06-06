package tools

import (
	"github.com/caioeverest/orpheus/internal/domain"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"tools",
	fx.Provide(
		NewResolver,
		NewYtDlp,
		func(r *Resolver) domain.ToolEnsurer { return r },
		func(y *YtDlp) domain.VideoSearcher { return y },
	),
)
