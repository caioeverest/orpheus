package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// cors allows the Wails desktop client (always a different origin from the
// cloud server) to call the API and open the SSE stream. Auth is header/token
// based with no cookies, so reflecting the request origin without credentials
// is safe; the guest app is same-origin and unaffected.
func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Orpheus-Host-Key")
			h.Set("Access-Control-Max-Age", "600")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
