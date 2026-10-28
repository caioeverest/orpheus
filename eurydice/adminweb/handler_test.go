package adminweb

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/domain"
)

type fakeUsers struct {
	seq   int64
	users map[int64]domain.User
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{users: map[int64]domain.User{}}
}

func (r *fakeUsers) Create(_ context.Context, u domain.User) (domain.User, error) {
	r.seq++
	u.ID = r.seq
	r.users[u.ID] = u
	return u, nil
}

func (r *fakeUsers) CreateFirst(_ context.Context, u domain.User) (domain.User, error) {
	if len(r.users) > 0 {
		return domain.User{}, domain.ErrInvalidState
	}
	return r.Create(context.Background(), u)
}

func (r *fakeUsers) Get(_ context.Context, id int64) (domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *fakeUsers) GetByUsername(_ context.Context, username string) (domain.User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *fakeUsers) List(context.Context) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, u)
	}
	return out, nil
}

func (r *fakeUsers) Count(context.Context) (int64, error) { return int64(len(r.users)), nil }

func (r *fakeUsers) UpdatePassword(context.Context, int64, string, bool) error { return nil }
func (r *fakeUsers) UpdateRole(context.Context, int64, domain.Role) error      { return nil }
func (r *fakeUsers) UpdateMustChangePassword(context.Context, int64, bool) error {
	return nil
}

func newEngine(t *testing.T) (*gin.Engine, *fakeUsers) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	users := newFakeUsers()
	h, err := NewHandler(usecase.NewManageUsers(users), zap.NewNop())
	if err != nil {
		t.Fatalf("new handler: %v", err)
	}
	engine := gin.New()
	h.Register(engine)
	return engine, users
}

func get(engine *gin.Engine, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func post(engine *gin.Engine, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rec, req)
	return rec
}

func TestSetupServesFormWhenEmpty(t *testing.T) {
	engine, _ := newEngine(t)

	rec := get(engine, "/setup")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("content-type = %q, want text/html", ct)
	}
	if !strings.Contains(rec.Body.String(), `id="setup-form"`) {
		t.Error("setup page missing its form")
	}
}

func TestAdminRedirectsToSetupWhenEmpty(t *testing.T) {
	engine, _ := newEngine(t)

	rec := get(engine, "/admin")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/setup" {
		t.Fatalf("status/location = %d %q, want 302 /setup", rec.Code, rec.Header().Get("Location"))
	}
}

func TestCreateFirstUserThenRedirectsToLogin(t *testing.T) {
	engine, users := newEngine(t)

	rec := post(engine, "/setup", `{"username":"everest","password":"everest-pass"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d body %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Username string `json:"username"`
		Role     string `json:"role"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.Username != "everest" || created.Role != "admin" {
		t.Fatalf("created = %+v", created)
	}
	if len(users.users) != 1 {
		t.Fatalf("users = %d, want 1", len(users.users))
	}

	// The setup form is gone: both the page and the endpoint redirect.
	rec = get(engine, "/setup")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/admin" {
		t.Fatalf("setup after create: status/location = %d %q, want 302 /admin",
			rec.Code, rec.Header().Get("Location"))
	}
	if rec := get(engine, "/admin"); rec.Code != http.StatusOK {
		t.Fatalf("admin after create: status = %d, want 200", rec.Code)
	}

	// A second first-account request is refused and creates nothing.
	rec = post(engine, "/setup", `{"username":"second","password":"second-pass"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second create: status %d, want 409", rec.Code)
	}
	if len(users.users) != 1 {
		t.Fatalf("users = %d after refused create, want 1", len(users.users))
	}
}

func TestCreateFirstUserValidatesInput(t *testing.T) {
	engine, users := newEngine(t)

	rec := post(engine, "/setup", `{"username":"everest","password":"short"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("short password: status %d, want 400", rec.Code)
	}
	rec = post(engine, "/setup", `{"username":"  ","password":"everest-pass"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("blank username: status %d, want 400", rec.Code)
	}
	if len(users.users) != 0 {
		t.Fatalf("users = %d after invalid input, want 0", len(users.users))
	}
}

func TestAdminAssetsServed(t *testing.T) {
	engine, _ := newEngine(t)

	rec := get(engine, "/admin/assets/setup.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
