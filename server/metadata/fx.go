package metadata

import (
	"github.com/caioeverest/orpheus/internal/domain"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"metadata",
	fx.Provide(
		NewITunes,
		func(i *ITunes) domain.MetadataProvider { return i },
	),
)
