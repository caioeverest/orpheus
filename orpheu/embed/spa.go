package embed

import (
	"net/http"
	"path"
)

// SPAFallback wraps an asset handler so client-side routes (extensionless GET
// paths such as "/play") resolve to index.html instead of 404. Wails' asset
// file server only serves real files, so without this the dedicated play window
// loads a 404 in a production build. The URL path is preserved, so the frontend
// router still sees "/play".
func SPAFallback(next http.Handler, index []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &captureWriter{header: http.Header{}}
		next.ServeHTTP(rec, r)

		if rec.status == http.StatusNotFound && r.Method == http.MethodGet && path.Ext(r.URL.Path) == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(index)
			return
		}

		for k, vs := range rec.header {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(rec.statusOr(http.StatusOK))
		_, _ = w.Write(rec.body)
	})
}

type captureWriter struct {
	header http.Header
	body   []byte
	status int
}

func (c *captureWriter) Header() http.Header { return c.header }

func (c *captureWriter) WriteHeader(status int) { c.status = status }

func (c *captureWriter) Write(p []byte) (int, error) {
	c.body = append(c.body, p...)
	return len(p), nil
}

func (c *captureWriter) statusOr(fallback int) int {
	if c.status == 0 {
		return fallback
	}
	return c.status
}
