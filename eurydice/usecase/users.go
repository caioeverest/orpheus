package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/caioeverest/orpheus/eurydice/auth"
	"github.com/caioeverest/orpheus/internal/domain"
)

// authTokenTTL is how long a login token stays valid.
const authTokenTTL = 30 * 24 * time.Hour

// ManageAuth handles login, token validation, and self-service password change.
type ManageAuth struct {
	users  domain.UserRepository
	tokens domain.AuthTokenRepository
}

func NewManageAuth(users domain.UserRepository, tokens domain.AuthTokenRepository) *ManageAuth {
	return &ManageAuth{users: users, tokens: tokens}
}

// Login verifies credentials and mints a fresh login token. An unknown user and
// a wrong password are indistinguishable to the caller.
func (m *ManageAuth) Login(ctx context.Context, username, password string) (domain.User, string, error) {
	user, err := m.users.GetByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.User{}, "", domain.ErrInvalidCredentials
		}
		return domain.User{}, "", fmt.Errorf("login: %w", err)
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		return domain.User{}, "", domain.ErrInvalidCredentials
	}

	token, err := auth.NewToken()
	if err != nil {
		return domain.User{}, "", err
	}
	if err := m.tokens.Create(ctx, auth.Hash(token), user.ID, time.Now().Add(authTokenTTL)); err != nil {
		return domain.User{}, "", fmt.Errorf("storing login token: %w", err)
	}
	_ = m.tokens.DeleteExpired(ctx)

	return user, token, nil
}

// Validate resolves a login token to its user, ErrInvalidCredentials when the
// token is unknown or expired.
func (m *ManageAuth) Validate(ctx context.Context, token string) (domain.User, error) {
	if token == "" {
		return domain.User{}, domain.ErrInvalidCredentials
	}
	tok, err := m.tokens.GetValid(ctx, auth.Hash(token))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.User{}, domain.ErrInvalidCredentials
		}
		return domain.User{}, fmt.Errorf("validating token: %w", err)
	}
	user, err := m.users.Get(ctx, tok.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.User{}, domain.ErrInvalidCredentials
		}
		return domain.User{}, fmt.Errorf("loading token user: %w", err)
	}
	return user, nil
}

func (m *ManageAuth) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return m.tokens.Delete(ctx, auth.Hash(token))
}

// ChangePassword verifies the current password, enforces the length rule, and
// stores the new hash, clearing any forced-change flag.
func (m *ManageAuth) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	user, err := m.users.Get(ctx, userID)
	if err != nil {
		return err
	}
	if !auth.CheckPassword(user.PasswordHash, oldPassword) {
		return fmt.Errorf("%w: current password is incorrect", domain.ErrValidation)
	}
	if err := auth.ValidatePassword(newPassword); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrValidation, err)
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return m.users.UpdatePassword(ctx, userID, hash, false)
}

// ManageUsers is the admin-only user administration surface. Every method
// re-checks the actor's role so authorization never depends on the transport
// layer alone.
type ManageUsers struct {
	users domain.UserRepository
}

func NewManageUsers(users domain.UserRepository) *ManageUsers {
	return &ManageUsers{users: users}
}

func (m *ManageUsers) Create(
	ctx context.Context, actor domain.User, username, password string, role domain.Role,
) (domain.User, error) {
	if err := m.authorize(actor); err != nil {
		return domain.User{}, err
	}
	record, err := newUserRecord(username, password, role, false)
	if err != nil {
		return domain.User{}, err
	}
	return m.users.Create(ctx, record)
}

// NeedsSetup reports whether the deployment has no accounts yet.
func (m *ManageUsers) NeedsSetup(ctx context.Context) (bool, error) {
	count, err := m.users.Count(ctx)
	if err != nil {
		return false, fmt.Errorf("counting users: %w", err)
	}
	return count == 0, nil
}

// CreateFirst creates the very first account, as an admin. It only succeeds
// while no account exists; afterwards it returns ErrInvalidState.
func (m *ManageUsers) CreateFirst(ctx context.Context, username, password string) (domain.User, error) {
	record, err := newUserRecord(username, password, domain.RoleAdmin, false)
	if err != nil {
		return domain.User{}, err
	}
	return m.users.CreateFirst(ctx, record)
}

func newUserRecord(username, password string, role domain.Role, mustChange bool) (domain.User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return domain.User{}, fmt.Errorf("%w: username is required", domain.ErrValidation)
	}
	if err := auth.ValidatePassword(password); err != nil {
		return domain.User{}, fmt.Errorf("%w: %w", domain.ErrValidation, err)
	}
	if !role.Valid() {
		return domain.User{}, fmt.Errorf("%w: unknown role %q", domain.ErrValidation, role)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	return domain.User{
		Username:           username,
		PasswordHash:       hash,
		Role:               role,
		MustChangePassword: mustChange,
	}, nil
}

func (m *ManageUsers) SetRole(
	ctx context.Context, actor domain.User, id int64, role domain.Role,
) error {
	if err := m.authorize(actor); err != nil {
		return err
	}
	if !role.Valid() {
		return fmt.Errorf("%w: unknown role %q", domain.ErrValidation, role)
	}
	return m.users.UpdateRole(ctx, id, role)
}

// ResetPassword sets an explicit password and forces the user to change it.
func (m *ManageUsers) ResetPassword(
	ctx context.Context, actor domain.User, id int64, newPassword string,
) error {
	if err := m.authorize(actor); err != nil {
		return err
	}
	if err := auth.ValidatePassword(newPassword); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrValidation, err)
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return m.users.UpdatePassword(ctx, id, hash, true)
}

// GenerateTempPassword stores a random temporary password and returns the
// plaintext exactly once.
func (m *ManageUsers) GenerateTempPassword(
	ctx context.Context, actor domain.User, id int64,
) (string, error) {
	if err := m.authorize(actor); err != nil {
		return "", err
	}
	password, err := auth.NewPassword()
	if err != nil {
		return "", err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", err
	}
	if err := m.users.UpdatePassword(ctx, id, hash, true); err != nil {
		return "", err
	}
	return password, nil
}

func (m *ManageUsers) ForceChange(ctx context.Context, actor domain.User, id int64, required bool) error {
	if err := m.authorize(actor); err != nil {
		return err
	}
	return m.users.UpdateMustChangePassword(ctx, id, required)
}

func (m *ManageUsers) List(ctx context.Context, actor domain.User) ([]domain.User, error) {
	if err := m.authorize(actor); err != nil {
		return nil, err
	}
	return m.users.List(ctx)
}

func (m *ManageUsers) authorize(actor domain.User) error {
	if actor.Role != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	return nil
}
