package domain

import (
	"context"
	"errors"
)

var (
	// ErrToolNotFound indicates a required external binary (yt-dlp) is missing.
	ErrToolNotFound = errors.New("required tool not found")
	// ErrNoMatch indicates a search produced no usable result.
	ErrNoMatch = errors.New("no matching video found")
)

// ToolEnsurer makes sure the external helper binaries are available before use,
// resolving from PATH/cache or downloading on first run.
type ToolEnsurer interface {
	EnsureBinaries(ctx context.Context) error
}
