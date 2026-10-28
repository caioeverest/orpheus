package paths

import "go.uber.org/fx"

var Module = fx.Module("paths", fx.Provide(NewPaths))
