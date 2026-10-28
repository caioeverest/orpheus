package db

import "fmt"

var ErrMissingDatabaseURL = fmt.Errorf("DATABASE_URL is required")
