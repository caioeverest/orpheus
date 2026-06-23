package serverlog

import "go.uber.org/fx"

var Module = fx.Module("serverlog", fx.Provide(New))
