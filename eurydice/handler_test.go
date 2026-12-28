package eurydice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/testutil"
)

func newEngine(t *testing.T) *gin.Engine {
	t.Helper()
	repo := testutil.NewSessions()
	if _, err := repo.CreateWithTokens(t.Context(), "hash", "tok-abc", "en", 0); err != nil {
		t.Fatal(err)
	}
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
	engine := newEngine(t)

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
	if body.SessionID != 1 {
		t.Errorf("sessionId = %d, want 1", body.SessionID)
	}
}

func TestResolveUnknownTokenIs404(t *testing.T) {
	t.Parallel()
	engine := newEngine(t)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/s/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestServeAppReturnsSPAIndex(t *testing.T) {
	t.Parallel()
	engine := newEngine(t)

	for _, path := range []string{"/", "/s/tok-abc"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
				t.Errorf("content-type = %q, want text/html", ct)
			}
			body := rec.Body.String()
			if !strings.Contains(body, `id="root"`) || !strings.Contains(body, `src="/guest/assets/`) {
				t.Error("guest page must load the Eurydice bundle")
			}
		})
	}
}
