package serverdb

import "go.uber.org/fx"

var Module = fx.Module("serverdb", fx.Provide(NewPool))
