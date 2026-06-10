package embed

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func stubAssets() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("INDEX"))
		case "/assets/app.js":
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("JS"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

func TestSPAFallbackServesIndexForClientRoute(t *testing.T) {
	t.Parallel()
	h := SPAFallback(stubAssets(), []byte("INDEX"))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/play", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 for /play", rec.Code)
	}
	if rec.Body.String() != "INDEX" {
		t.Errorf("body = %q, want INDEX", rec.Body.String())
	}
}

func TestSPAFallbackPassesThroughRealFiles(t *testing.T) {
	t.Parallel()
	h := SPAFallback(stubAssets(), []byte("INDEX"))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "JS" {
		t.Fatalf("got %d %q, want 200 JS", rec.Code, rec.Body.String())
	}
}

func TestSPAFallbackKeeps404ForMissingAsset(t *testing.T) {
	t.Parallel()
	h := SPAFallback(stubAssets(), []byte("INDEX"))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing.png", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 for missing file with extension", rec.Code)
	}
}
