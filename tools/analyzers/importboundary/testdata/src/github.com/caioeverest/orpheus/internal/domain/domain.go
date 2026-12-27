package domain

import (
	_ "strings"

	_ "github.com/caioeverest/orpheus/eurydice/repository/postgres" // want "internal/domain must not import"
	_ "go.uber.org/fx"                                              // want "internal/domain must not import"
)
