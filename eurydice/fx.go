package eurydice

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/server/httpserver"
)

var Module = fx.Module(
	"eurydice",
	fx.Provide(NewHandler),
	fx.Invoke(registerRoutes),
)

func registerRoutes(s *httpserver.Server, h *Handler) {
	h.Register(s.Engine())
}
