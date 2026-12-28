package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/server/config"
)

func TestSiteRouting(t *testing.T) {
	const guest = "eurydice.example.test"
	const admin = "hades.example.test"
	t.Setenv("ORPHEUS_PUBLIC_URL", "https://"+guest)
	t.Setenv("ORPHEUS_HADES_HOST", admin)
	t.Setenv("ORPHEUS_SETUP_PASSWORD", "")
	cfg, err := config.Load()
	require.NoError(t, err)
	engine := NewServer(cfg, zap.NewNop()).Engine()
	for _, path := range []string{
		"/", "/admin", "/admin/api/users", "/setup", "/s/:token", "/api/s/:token",
		"/guest/*asset", "/sessions", "/auth/me", "/healthz",
	} {
		engine.GET(path, func(c *gin.Context) { c.Status(http.StatusOK) })
	}

	for _, tc := range []struct {
		host, path string
		status     int
	}{
		{guest, "/", 200},
		{admin, "/", 302},
		{"HADES.example.test:443", "/admin", 200},
		{admin, "/setup", 404},
		{admin, "/admin/api/users", 200},
		{guest, "/admin/api/users", 404},
		{guest, "/setup", 404},
		{guest, "/admin", 404},
		{admin, "/s/test", 404},
		{admin, "/api/s/test", 404},
		{admin, "/guest/app.js", 404},
		{guest, "/s/test", 200},
		{guest, "/sessions", 200},
		{admin, "/sessions", 200},
		{admin, "/auth/me", 200},
		{"unknown.test", "/setup", 404},
		{"unknown.test", "/sessions", 404},
		{"unknown.test", "/healthz", 200},
	} {
		t.Run(tc.host+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "https://"+tc.host+tc.path, nil)
			req.Header.Set("X-Forwarded-Host", admin)
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code)
			if tc.status == http.StatusFound {
				require.Equal(t, "/admin", rec.Header().Get("Location"))
			}
		})
	}
}

func TestSplitHostSetupRequiresCredentials(t *testing.T) {
	const admin = "hades.example.test"
	secret := t.Name()
	t.Setenv("ORPHEUS_PUBLIC_URL", "https://eurydice.example.test")
	t.Setenv("ORPHEUS_HADES_HOST", admin)
	t.Setenv("ORPHEUS_SETUP_PASSWORD", secret)
	cfg, err := config.Load()
	require.NoError(t, err)
	engine := NewServer(cfg, zap.NewNop()).Engine()
	engine.Any("/setup", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, tc := range []struct {
		host, password, origin string
		status                 int
	}{
		{admin, "", "", 401},
		{admin, "wrong", "", 401},
		{admin, secret, "https://other.example.test", 403},
		{admin, secret, "https://" + admin, 200},
		{"eurydice.example.test", secret, "", 404},
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			req := httptest.NewRequest(method, "https://"+tc.host+"/setup", nil)
			req.Header.Set("Origin", tc.origin)
			if tc.password != "" {
				req.SetBasicAuth("setup", tc.password)
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code, "%s %s", method, tc.host)
		}
	}
}

func TestLocalServerSharesOneHost(t *testing.T) {
	engine := NewServer(config.Config{PublicURL: "http://localhost:8080"}, zap.NewNop()).Engine()
	for _, path := range []string{"/setup", "/admin", "/s/test"} {
		engine.GET(path, func(c *gin.Context) { c.Status(http.StatusOK) })
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost:8080"+path, nil))
		require.Equal(t, http.StatusOK, rec.Code)
	}
}
