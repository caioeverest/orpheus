package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/caioeverest/orpheus/eurydice/auth"
	"github.com/caioeverest/orpheus/internal/domain"
)

type memUserRepo struct {
	seq   int64
	users map[int64]domain.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{users: map[int64]domain.User{}}
}

func (r *memUserRepo) Create(_ context.Context, u domain.User) (domain.User, error) {
	for _, existing := range r.users {
		if existing.Username == u.Username {
			return domain.User{}, domain.ErrUsernameTaken
		}
	}
	r.seq++
	u.ID = r.seq
	u.CreatedAt = time.Now()
	u.UpdatedAt = u.CreatedAt
	r.users[u.ID] = u
	return u, nil
}

func (r *memUserRepo) CreateFirst(_ context.Context, u domain.User) (domain.User, error) {
	if len(r.users) > 0 {
		return domain.User{}, domain.ErrInvalidState
	}
	return r.Create(context.Background(), u)
}

func (r *memUserRepo) Get(_ context.Context, id int64) (domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *memUserRepo) GetByUsername(_ context.Context, username string) (domain.User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *memUserRepo) List(context.Context) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, u)
	}
	return out, nil
}

func (r *memUserRepo) Count(context.Context) (int64, error) { return int64(len(r.users)), nil }

func (r *memUserRepo) UpdatePassword(_ context.Context, id int64, hash string, mustChange bool) error {
	u, ok := r.users[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.PasswordHash = hash
	u.MustChangePassword = mustChange
	r.users[id] = u
	return nil
}

func (r *memUserRepo) UpdateRole(_ context.Context, id int64, role domain.Role) error {
	u, ok := r.users[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.Role = role
	r.users[id] = u
	return nil
}

func (r *memUserRepo) UpdateMustChangePassword(_ context.Context, id int64, mustChange bool) error {
	u, ok := r.users[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.MustChangePassword = mustChange
	r.users[id] = u
	return nil
}

type memTokenRepo struct {
	rows map[string]domain.AuthToken
}

func newMemTokenRepo() *memTokenRepo {
	return &memTokenRepo{rows: map[string]domain.AuthToken{}}
}

func (r *memTokenRepo) Create(_ context.Context, hash string, userID int64, expiresAt time.Time) error {
	r.rows[hash] = domain.AuthToken{TokenHash: hash, UserID: userID, ExpiresAt: expiresAt}
	return nil
}

func (r *memTokenRepo) GetValid(_ context.Context, hash string) (domain.AuthToken, error) {
	tok, ok := r.rows[hash]
	if !ok || !tok.ExpiresAt.After(time.Now()) {
		return domain.AuthToken{}, domain.ErrUserNotFound
	}
	return tok, nil
}

func (r *memTokenRepo) Delete(_ context.Context, hash string) error {
	delete(r.rows, hash)
	return nil
}

func (r *memTokenRepo) DeleteExpired(context.Context) error {
	for hash, tok := range r.rows {
		if !tok.ExpiresAt.After(time.Now()) {
			delete(r.rows, hash)
		}
	}
	return nil
}

func seedUser(t *testing.T, repo *memUserRepo, username, password string, role domain.Role, mustChange bool) domain.User {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	u, err := repo.Create(context.Background(), domain.User{
		Username: username, PasswordHash: hash, Role: role, MustChangePassword: mustChange,
	})
	if err != nil {
		t.Fatalf("seed %s: %v", username, err)
	}
	return u
}

func TestManageAuthLoginValidateLogout(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	tokens := newMemTokenRepo()
	now := time.Now().Truncate(time.Second)
	uc := NewManageAuth(users, tokens, func() time.Time { return now })
	user := seedUser(t, users, "ana", "ana-pass-123", domain.RoleUser, false)

	if _, _, err := uc.Login(ctx, "ana", "wrong"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("wrong password = %v, want ErrInvalidCredentials", err)
	}
	if _, _, err := uc.Login(ctx, "nobody", "x"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("unknown user = %v, want ErrInvalidCredentials", err)
	}

	got, token, err := uc.Login(ctx, "ana", "ana-pass-123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if got.ID != user.ID || token == "" {
		t.Fatal("login returned the wrong user or an empty token")
	}
	if expiry := tokens.rows[auth.Hash(token)].ExpiresAt; !expiry.Equal(now.Add(authTokenTTL)) {
		t.Fatalf("unexpected token expiry %v", expiry)
	}

	validated, err := uc.Validate(ctx, token)
	if err != nil || validated.ID != user.ID {
		t.Fatalf("validate = %+v, %v", validated, err)
	}
	if _, err := uc.Validate(ctx, "bogus"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("validate bogus = %v, want ErrInvalidCredentials", err)
	}

	if err := uc.Logout(ctx, token); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := uc.Validate(ctx, token); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("validate after logout = %v, want ErrInvalidCredentials", err)
	}
}

func TestManageAuthExpiredTokenRejected(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	tokens := newMemTokenRepo()
	uc := NewManageAuth(users, tokens, time.Now)
	user := seedUser(t, users, "ana", "ana-pass-123", domain.RoleUser, false)

	if err := tokens.Create(ctx, auth.Hash("stale"), user.ID, time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := uc.Validate(ctx, "stale"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expired token = %v, want ErrInvalidCredentials", err)
	}
}

func TestManageAuthChangePassword(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	uc := NewManageAuth(users, newMemTokenRepo(), time.Now)
	user := seedUser(t, users, "ana", "ana-pass-123", domain.RoleUser, true)

	if err := uc.ChangePassword(ctx, user.ID, "wrong", "ana-new-pass"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("wrong old = %v, want ErrValidation", err)
	}
	if err := uc.ChangePassword(ctx, user.ID, "ana-pass-123", "short"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("short new = %v, want ErrValidation", err)
	}
	if err := uc.ChangePassword(ctx, user.ID, "ana-pass-123", "ana-new-pass"); err != nil {
		t.Fatalf("change: %v", err)
	}
	stored := users.users[user.ID]
	if stored.MustChangePassword {
		t.Fatal("must_change_password not cleared")
	}
	if !auth.CheckPassword(stored.PasswordHash, "ana-new-pass") {
		t.Fatal("new password not stored")
	}
}

func TestManageUsersRequiresAdminActor(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	uc := NewManageUsers(users)
	normal := domain.User{ID: 1, Username: "ana", Role: domain.RoleUser}
	admin := domain.User{ID: 2, Username: "root", Role: domain.RoleAdmin}

	if _, err := uc.Create(ctx, normal, "bob", "bob-pass-123", domain.RoleUser); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("create as user = %v, want ErrForbidden", err)
	}
	if err := uc.SetRole(ctx, normal, 1, domain.RoleAdmin); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("set role as user = %v, want ErrForbidden", err)
	}
	if _, err := uc.GenerateTempPassword(ctx, normal, 1); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("temp password as user = %v, want ErrForbidden", err)
	}
	if _, err := uc.List(ctx, normal); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("list as user = %v, want ErrForbidden", err)
	}

	created, err := uc.Create(ctx, admin, "bob", "bob-pass-123", domain.RoleUser)
	if err != nil {
		t.Fatalf("admin create: %v", err)
	}
	if created.Role != domain.RoleUser {
		t.Fatalf("created role = %q", created.Role)
	}

	if _, err := uc.Create(ctx, admin, "  ", "bob-pass-123", domain.RoleUser); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("blank username = %v, want ErrValidation", err)
	}
	if _, err := uc.Create(ctx, admin, "eve", "bob-pass-123", domain.Role("superuser")); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("bad role = %v, want ErrValidation", err)
	}
	if _, err := uc.Create(ctx, admin, "bob", "bob-pass-123", domain.RoleUser); !errors.Is(err, domain.ErrUsernameTaken) {
		t.Fatalf("duplicate = %v, want ErrUsernameTaken", err)
	}
}

func TestManageUsersTempPasswordAndForceChange(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	uc := NewManageUsers(users)
	admin := domain.User{ID: 1, Username: "root", Role: domain.RoleAdmin}
	target := seedUser(t, users, "bob", "bob-pass-123", domain.RoleUser, false)

	password, err := uc.GenerateTempPassword(ctx, admin, target.ID)
	if err != nil {
		t.Fatalf("temp password: %v", err)
	}
	if len(password) != 12 {
		t.Fatalf("temp password length = %d, want 12", len(password))
	}
	if strings.ContainsAny(password, "0O1lI") {
		t.Fatalf("temp password has ambiguous glyphs: %q", password)
	}
	stored := users.users[target.ID]
	if !stored.MustChangePassword || !auth.CheckPassword(stored.PasswordHash, password) {
		t.Fatal("temp password not stored with forced change")
	}

	if err := uc.ForceChange(ctx, admin, target.ID, false); err != nil {
		t.Fatalf("force change: %v", err)
	}
	if users.users[target.ID].MustChangePassword {
		t.Fatal("force change off did not clear the flag")
	}
}

func TestCreateFirstOnlyOnEmptyTable(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	uc := NewManageUsers(users)

	needs, err := uc.NeedsSetup(ctx)
	if err != nil || !needs {
		t.Fatalf("NeedsSetup on empty table = %v, %v; want true", needs, err)
	}

	created, err := uc.CreateFirst(ctx, "  owner  ", "owner-pass")
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	if created.Username != "owner" || created.Role != domain.RoleAdmin {
		t.Fatalf("created = %+v", created)
	}
	if created.MustChangePassword {
		t.Fatal("the account its owner just chose a password for must not be forced to change it")
	}
	if !auth.CheckPassword(created.PasswordHash, "owner-pass") {
		t.Fatal("password not stored")
	}

	needs, err = uc.NeedsSetup(ctx)
	if err != nil || needs {
		t.Fatalf("NeedsSetup after create = %v, %v; want false", needs, err)
	}

	if _, err := uc.CreateFirst(ctx, "second", "second-pass"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("second create = %v, want ErrInvalidState", err)
	}
	if len(users.users) != 1 {
		t.Fatalf("table changed after refused create: %d users", len(users.users))
	}

	if _, err := uc.CreateFirst(ctx, "third", "short"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("short password = %v, want ErrValidation", err)
	}
}
