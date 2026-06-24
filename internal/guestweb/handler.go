package guestweb

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/domain"
)

type Handler struct {
	repo   domain.CloudSessionRepository
	assets http.Handler
	index  []byte
	log    *zap.Logger
}

func NewHandler(repo domain.CloudSessionRepository, log *zap.Logger) (*Handler, error) {
	sub, err := assetsFS()
	if err != nil {
		return nil, fmt.Errorf("opening guest assets: %w", err)
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return nil, fmt.Errorf("reading guest index: %w", err)
	}
	return &Handler{
		repo:   repo,
		assets: http.FileServer(http.FS(sub)),
		index:  index,
		log:    log,
	}, nil
}

func (h *Handler) Register(engine *gin.Engine) {
	engine.GET("/s/:token", h.serveApp)
	engine.GET("/api/s/:token", h.resolve)
	engine.GET("/guest/*filepath", h.serveAsset)
}

// serveApp serves the SPA index for any /s/{token} route. The session token is
// exposed to the page through the URL path itself; the app reads it from
// location.pathname (no per-request HTML rewriting needed).
func (h *Handler) serveApp(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write(h.index)
}

func (h *Handler) serveAsset(c *gin.Context) {
	http.StripPrefix("/guest/", h.assets).ServeHTTP(c.Writer, c.Request)
}

// resolve maps a session token to its numeric session id. Knowing the token is
// the guest's only credential, so the lookup itself is the authorization: an
// unknown token yields 404.
func (h *Handler) resolve(c *gin.Context) {
	sess, err := h.repo.GetBySessionToken(c.Request.Context(), c.Param("token"))
	if err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}
		h.log.Error("resolving session token", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"sessionId": sess.ID,
		"locale":    sess.Locale,
		"active":    sess.Active(),
	})
}
