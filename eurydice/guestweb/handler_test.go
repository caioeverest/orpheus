package guestweb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/domain"
)

type fakeRepo struct {
	token  string
	id     int64
	locale string
}

func (f fakeRepo) CreateWithTokens(context.Context, string, string, string, int64) (domain.Session, error) {
	return domain.Session{}, nil
}

func (f fakeRepo) GetBySessionToken(_ context.Context, tok string) (domain.Session, error) {
	if tok == f.token {
		return domain.Session{ID: f.id, Locale: f.locale}, nil
	}
	return domain.Session{}, domain.ErrSessionNotFound
}

func (f fakeRepo) HostTokenHash(context.Context, int64) (string, error) { return "", nil }

func newEngine(t *testing.T, repo domain.CloudSessionRepository) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h, err := NewHandler(repo, zap.NewNop())
	if err != nil {
		t.Fatalf("new handler: %v", err)
	}
	engine := gin.New()
	h.Register(engine)
	return engine
}

func TestResolveReturnsSessionID(t *testing.T) {
	t.Parallel()
	engine := newEngine(t, fakeRepo{token: "tok-abc", id: 42})

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/s/tok-abc", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct {
		SessionID int64 `json:"sessionId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.SessionID != 42 {
		t.Errorf("sessionId = %d, want 42", body.SessionID)
	}
}

func TestResolveUnknownTokenIs404(t *testing.T) {
	t.Parallel()
	engine := newEngine(t, fakeRepo{token: "tok-abc", id: 42})

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/s/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestServeAppReturnsSPAIndex(t *testing.T) {
	t.Parallel()
	engine := newEngine(t, fakeRepo{token: "tok-abc", id: 42})

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/s/tok-abc", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("content-type = %q, want text/html", ct)
	}
	if !strings.Contains(rec.Body.String(), `id="root"`) {
		t.Errorf("index body missing root mount node")
	}
}
