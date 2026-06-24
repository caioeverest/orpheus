package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/internal/auth"
	"github.com/caioeverest/orpheus/internal/domain"
	"github.com/caioeverest/orpheus/internal/serverconfig"
)

const (
	hostKeyHeader = "X-Orpheus-Host-Key"

	ctxRole      = "orpheus_role"
	ctxSessionID = "orpheus_session_id"

	roleHost  = "host"
	roleGuest = "guest"
)

type Auth struct {
	cfg  serverconfig.Config
	repo domain.CloudSessionRepository
}

func NewAuth(cfg serverconfig.Config, repo domain.CloudSessionRepository) *Auth {
	return &Auth{cfg: cfg, repo: repo}
}

// bearer extracts the caller's token from the Authorization header, falling
// back to the access_token query parameter. EventSource cannot set headers, so
// SSE clients pass the session/host token as a query parameter instead.
func bearer(c *gin.Context) string {
	const prefix = "Bearer "
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(h, prefix) {
		return strings.TrimSpace(h[len(prefix):])
	}
	return strings.TrimSpace(c.Query("access_token"))
}

func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// RequireHostKey gates the bootstrap host endpoints behind the shared key.
func (a *Auth) RequireHostKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !auth.EqualConst(c.GetHeader(hostKeyHeader), a.cfg.HostKey) {
			abort(c, http.StatusUnauthorized, "invalid host key")
			return
		}
		c.Next()
	}
}

// RequireHostToken gates per-session host control behind the session's host token.
func (a *Auth) RequireHostToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			abort(c, http.StatusBadRequest, "invalid session id")
			return
		}
		hash, err := a.repo.HostTokenHash(c.Request.Context(), id)
		if err != nil {
			a.failSession(c, err)
			return
		}
		tok := bearer(c)
		if tok == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}
		if !auth.EqualHash(tok, hash) {
			abort(c, http.StatusForbidden, "host token required")
			return
		}
		c.Set(ctxRole, roleHost)
		c.Set(ctxSessionID, id)
		c.Next()
	}
}

// RequireHostControl accepts the shared host key (the desktop can manage any
// session) or the session's own host token, so old sessions can be closed from
// the client without holding each one's token.
func (a *Auth) RequireHostControl() gin.HandlerFunc {
	hostToken := a.RequireHostToken()
	return func(c *gin.Context) {
		if auth.EqualConst(c.GetHeader(hostKeyHeader), a.cfg.HostKey) {
			id, ok := pathID(c)
			if !ok {
				abort(c, http.StatusBadRequest, "invalid session id")
				return
			}
			c.Set(ctxRole, roleHost)
			c.Set(ctxSessionID, id)
			c.Next()
			return
		}
		hostToken(c)
	}
}

// RequireSessionAccess accepts either the session's host token (host) or its
// session token (guest) for read and guest-scoped operations.
func (a *Auth) RequireSessionAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			abort(c, http.StatusBadRequest, "invalid session id")
			return
		}
		hash, err := a.repo.HostTokenHash(c.Request.Context(), id)
		if err != nil {
			a.failSession(c, err)
			return
		}
		tok := bearer(c)
		if tok == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}
		if auth.EqualHash(tok, hash) {
			c.Set(ctxRole, roleHost)
			c.Set(ctxSessionID, id)
			c.Next()
			return
		}
		sess, err := a.repo.GetBySessionToken(c.Request.Context(), tok)
		if err == nil && sess.ID == id {
			c.Set(ctxRole, roleGuest)
			c.Set(ctxSessionID, id)
			c.Next()
			return
		}
		abort(c, http.StatusForbidden, "token not valid for session")
	}
}

// RequireSearchAccess accepts the host key or any valid session token, since
// search is not scoped to a single session in the route.
func (a *Auth) RequireSearchAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		if auth.EqualConst(c.GetHeader(hostKeyHeader), a.cfg.HostKey) {
			c.Set(ctxRole, roleHost)
			c.Next()
			return
		}
		tok := bearer(c)
		if tok == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}
		if _, err := a.repo.GetBySessionToken(c.Request.Context(), tok); err != nil {
			abort(c, http.StatusForbidden, "valid session token required")
			return
		}
		c.Set(ctxRole, roleGuest)
		c.Next()
	}
}

func (a *Auth) failSession(c *gin.Context, err error) {
	if errors.Is(err, domain.ErrSessionNotFound) {
		abort(c, http.StatusNotFound, "session not found")
		return
	}
	abort(c, http.StatusInternalServerError, "internal error")
}

func roleOf(c *gin.Context) string {
	v, _ := c.Get(ctxRole)
	s, _ := v.(string)
	return s
}

func sessionIDOf(c *gin.Context) int64 {
	v, _ := c.Get(ctxSessionID)
	id, _ := v.(int64)
	return id
}
