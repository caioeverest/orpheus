package httpserver

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

var Module = fx.Module(
	"httpserver",
	fx.Provide(
		NewServer,
		NewHealthHandler,
	),
	fx.Invoke(registerRoutes),
	fx.Invoke(registerLifecycle),
)

func registerRoutes(s *Server, health *HealthHandler) {
	health.Register(s.Engine())
}

func registerLifecycle(lc fx.Lifecycle, s *Server) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				if err := s.Start(); err != nil {
					s.log.Error("http server stopped", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			return s.Stop()
		},
	})
}
