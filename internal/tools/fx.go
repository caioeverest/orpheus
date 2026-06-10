package tools

import (
	"context"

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
	fx.Invoke(registerLifecycle),
)

func registerLifecycle(lc fx.Lifecycle, r *Resolver) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			// Prefetch yt-dlp into the cache off the launch PATH so the first
			// search in a packaged GUI app is instant. Best-effort: search also
			// self-heals if this is still running or has failed.
			go func() { _ = r.EnsureBinaries(context.Background()) }()
			return nil
		},
	})
}
