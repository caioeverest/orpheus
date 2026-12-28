package httpserver

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/server/config"
)

func routeSites(cfg config.Config) gin.HandlerFunc {
	var setup gin.HandlerFunc
	if cfg.SetupPassword != "" {
		setup = gin.BasicAuth(gin.Accounts{"setup": cfg.SetupPassword})
	}
	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "/healthz" {
			return
		}
		host, _, _ := strings.Cut(c.Request.Host, ":")
		switch strings.ToLower(host) {
		case cfg.HadesHost:
			switch path {
			case "/":
				c.Redirect(http.StatusFound, "/admin")
				c.Abort()
				return
			case "/setup":
				if setup == nil {
					c.AbortWithStatus(http.StatusNotFound)
				} else if origin := c.GetHeader("Origin"); origin != "" && origin != "https://"+cfg.HadesHost {
					c.AbortWithStatus(http.StatusForbidden)
				} else {
					setup(c)
				}
				return
			}
			if strings.HasPrefix(path, "/s/") || strings.HasPrefix(path, "/guest/") ||
				strings.HasPrefix(path, "/api/s/") {
				c.AbortWithStatus(http.StatusNotFound)
			}
		case cfg.GuestHost:
			if path == "/setup" || path == "/admin" || strings.HasPrefix(path, "/admin/") {
				c.AbortWithStatus(http.StatusNotFound)
			}
		default:
			c.AbortWithStatus(http.StatusNotFound)
		}
	}
}
