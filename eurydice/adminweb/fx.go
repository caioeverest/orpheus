package adminweb

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/eurydice/httpserver"
)

var Module = fx.Module(
	"adminweb",
	fx.Provide(NewHandler),
	fx.Invoke(registerRoutes),
)

func registerRoutes(s *httpserver.Server, h *Handler) {
	h.Register(s.Engine())
}
