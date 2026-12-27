package usecase

import (
	_ "github.com/caioeverest/orpheus/eurydice/repository/postgres" // want "eurydice/usecase must not import"
	_ "github.com/caioeverest/orpheus/internal/domain"
)
