package domain

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrUserNotFound is returned when a user or token lookup matches no row.
	ErrUserNotFound = errors.New("user not found")
	// ErrUsernameTaken is returned when a username collides with an existing one.
	ErrUsernameTaken = errors.New("username taken")
	// ErrInvalidCredentials is returned when a login or password check fails.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrForbidden is returned when an authenticated actor lacks the role.
	ErrForbidden = errors.New("forbidden")
)

// Role is a user's access level. Admins manage users and every session;
// normal users only manage their own sessions.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

func (r Role) Valid() bool {
	return r == RoleUser || r == RoleAdmin
}

type User struct {
	ID                 int64
	Username           string
	PasswordHash       string
	Role               Role
	MustChangePassword bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type UserRepository interface {
	Create(ctx context.Context, u User) (User, error)
	// CreateFirst creates u only while the table is empty, atomically;
	// ErrInvalidState when an account already exists.
	CreateFirst(ctx context.Context, u User) (User, error)
	Get(ctx context.Context, id int64) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
	List(ctx context.Context) ([]User, error)
	Count(ctx context.Context) (int64, error)
	UpdatePassword(ctx context.Context, id int64, passwordHash string, mustChange bool) error
	UpdateRole(ctx context.Context, id int64, role Role) error
	UpdateMustChangePassword(ctx context.Context, id int64, mustChange bool) error
}

// AuthToken is a persisted login token; only its hash is stored.
type AuthToken struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
}

type AuthTokenRepository interface {
	Create(ctx context.Context, tokenHash string, userID int64, expiresAt time.Time) error
	// GetValid returns the token when it exists and has not expired;
	// otherwise ErrUserNotFound.
	GetValid(ctx context.Context, tokenHash string) (AuthToken, error)
	Delete(ctx context.Context, tokenHash string) error
	DeleteExpired(ctx context.Context) error
}
