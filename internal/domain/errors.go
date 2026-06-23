package domain

import "errors"

// Cross-cutting errors translated to HTTP status at the transport edge.
var (
	// ErrPermissionDenied is an authenticated caller acting beyond its role.
	ErrPermissionDenied = errors.New("permission denied")
	// ErrInvalidState is an operation that conflicts with the current state.
	ErrInvalidState = errors.New("invalid state")
	// ErrValidation is a malformed or incomplete request payload.
	ErrValidation = errors.New("validation failed")
)
