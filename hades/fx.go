package hades

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/server/httpserver"
)

var Module = fx.Module(
	"hades",
	fx.Provide(NewHandler),
	fx.Invoke(registerRoutes),
)

func registerRoutes(s *httpserver.Server, h *Handler) {
	h.Register(s.Engine())
}
