package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/domain"
)

const userColumns = `id, username, password_hash, role, must_change_password, created_at, updated_at`

// UserRepo stores users and their login tokens.
type UserRepo struct {
	pool *pgxpool.Pool
}

var _ domain.UserRepository = (*UserRepo)(nil)

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

// AuthTokenRepo stores login tokens (hashed) separately from users so the two
// repository ports can each keep their natural Create signature.
type AuthTokenRepo struct {
	pool *pgxpool.Pool
}

var _ domain.AuthTokenRepository = (*AuthTokenRepo)(nil)

func NewAuthTokenRepo(pool *pgxpool.Pool) *AuthTokenRepo {
	return &AuthTokenRepo{pool: pool}
}

func (r *UserRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO users (username, password_hash, role, must_change_password)
		 VALUES ($1, $2, $3, $4) RETURNING `+userColumns,
		u.Username, u.PasswordHash, string(u.Role), u.MustChangePassword)
	return scanUser(row)
}

func (r *UserRepo) CreateFirst(ctx context.Context, u domain.User) (domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.User{}, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// The table lock makes the emptiness check atomic, so two concurrent
	// first-run requests can't both create an account.
	if _, err := tx.Exec(ctx, `LOCK TABLE users IN EXCLUSIVE MODE`); err != nil {
		return domain.User{}, fmt.Errorf("locking users: %w", err)
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&exists); err != nil {
		return domain.User{}, fmt.Errorf("checking users: %w", err)
	}
	if exists {
		return domain.User{}, domain.ErrInvalidState
	}

	created, err := scanUser(tx.QueryRow(ctx,
		`INSERT INTO users (username, password_hash, role, must_change_password)
		 VALUES ($1, $2, $3, $4) RETURNING `+userColumns,
		u.Username, u.PasswordHash, string(u.Role), u.MustChangePassword))
	if err != nil {
		return domain.User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, fmt.Errorf("commit: %w", err)
	}
	return created, nil
}

func (r *UserRepo) Get(ctx context.Context, id int64) (domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE username = $1`, username))
}

func (r *UserRepo) List(ctx context.Context) ([]domain.User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+userColumns+` FROM users ORDER BY username`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var out []domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *UserRepo) Count(ctx context.Context) (int64, error) {
	var n int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

func (r *UserRepo) UpdatePassword(
	ctx context.Context, id int64, passwordHash string, mustChange bool,
) error {
	return r.execUser(ctx, `UPDATE users
		SET password_hash = $2, must_change_password = $3, updated_at = now()
		WHERE id = $1`, id, passwordHash, mustChange)
}

func (r *UserRepo) UpdateRole(ctx context.Context, id int64, role domain.Role) error {
	return r.execUser(ctx, `UPDATE users
		SET role = $2, updated_at = now()
		WHERE id = $1`, id, string(role))
}

func (r *UserRepo) UpdateMustChangePassword(ctx context.Context, id int64, mustChange bool) error {
	return r.execUser(ctx, `UPDATE users
		SET must_change_password = $2, updated_at = now()
		WHERE id = $1`, id, mustChange)
}

func (r *UserRepo) execUser(ctx context.Context, sql string, args ...any) error {
	tag, err := r.pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *AuthTokenRepo) Create(
	ctx context.Context, tokenHash string, userID int64, expiresAt time.Time,
) error {
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO auth_tokens (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		tokenHash, userID, expiresAt); err != nil {
		return fmt.Errorf("create auth token: %w", err)
	}
	return nil
}

func (r *AuthTokenRepo) GetValid(ctx context.Context, tokenHash string) (domain.AuthToken, error) {
	var tok domain.AuthToken
	if err := r.pool.QueryRow(ctx,
		`SELECT token_hash, user_id, expires_at FROM auth_tokens
		 WHERE token_hash = $1 AND expires_at > now()`, tokenHash,
	).Scan(&tok.TokenHash, &tok.UserID, &tok.ExpiresAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.AuthToken{}, domain.ErrUserNotFound
		}
		return domain.AuthToken{}, fmt.Errorf("get auth token: %w", err)
	}
	return tok, nil
}

func (r *AuthTokenRepo) Delete(ctx context.Context, tokenHash string) error {
	if _, err := r.pool.Exec(ctx,
		`DELETE FROM auth_tokens WHERE token_hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("delete auth token: %w", err)
	}
	return nil
}

func (r *AuthTokenRepo) DeleteExpired(ctx context.Context) error {
	if _, err := r.pool.Exec(ctx,
		`DELETE FROM auth_tokens WHERE expires_at <= now()`); err != nil {
		return fmt.Errorf("delete expired auth tokens: %w", err)
	}
	return nil
}

func scanUser(row pgx.Row) (domain.User, error) {
	var (
		u    domain.User
		role string
	)
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &role,
		&u.MustChangePassword, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		if isUniqueViolation(err) {
			return domain.User{}, domain.ErrUsernameTaken
		}
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	u.Role = domain.Role(role)
	return u, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
