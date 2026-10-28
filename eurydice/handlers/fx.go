package handlers

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/eurydice/httpserver"
)

var Module = fx.Module(
	"handlers",
	fx.Provide(
		NewAuth,
		NewRouter,
	),
	fx.Invoke(registerRoutes),
)

func registerRoutes(s *httpserver.Server, r *Router) {
	r.Register(s.Engine())
}
