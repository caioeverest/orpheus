package httpserver

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func routeSites(guestHost, hadesHost string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "/healthz" {
			return
		}
		host, _, _ := strings.Cut(c.Request.Host, ":")
		switch strings.ToLower(host) {
		case hadesHost:
			if path == "/" {
				c.Redirect(http.StatusFound, "/admin")
				c.Abort()
				return
			}
			if strings.HasPrefix(path, "/s/") || strings.HasPrefix(path, "/guest/") ||
				strings.HasPrefix(path, "/api/s/") {
				c.AbortWithStatus(http.StatusNotFound)
			}
		case guestHost:
			if path == "/setup" || path == "/admin" || strings.HasPrefix(path, "/admin/") {
				c.AbortWithStatus(http.StatusNotFound)
			}
		default:
			c.AbortWithStatus(http.StatusNotFound)
		}
	}
}
