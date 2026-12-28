package domain

import (
	_ "strings"

	_ "github.com/caioeverest/orpheus/server/repository/postgres" // want "internal/domain must not import"
	_ "go.uber.org/fx"                                              // want "internal/domain must not import"
)
