package buildinfo

import "go.uber.org/fx"

var Module = fx.Module("buildinfo", fx.Provide(New))
