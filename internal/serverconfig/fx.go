package serverconfig

import "go.uber.org/fx"

var Module = fx.Module("serverconfig", fx.Provide(Load))
