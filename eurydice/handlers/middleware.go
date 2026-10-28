package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/eurydice/auth"
	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/domain"
)

const (
	ctxUser      = "orpheus_user"
	ctxRole      = "orpheus_role"
	ctxSessionID = "orpheus_session_id"

	roleHost  = "host"
	roleGuest = "guest"
)

// Auth resolves the caller's identity for each route: a logged-in user token,
// or — for the guest-facing routes — a session's own host or session token.
type Auth struct {
	authz    *usecase.ManageAuth
	repo     domain.CloudSessionRepository
	sessions domain.SessionRepository
}

func NewAuth(
	authz *usecase.ManageAuth,
	repo domain.CloudSessionRepository,
	sessions domain.SessionRepository,
) *Auth {
	return &Auth{authz: authz, repo: repo, sessions: sessions}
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

// RequireUser gates a route behind a valid login token.
func (a *Auth) RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := bearer(c)
		if tok == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}
		user, err := a.authz.Validate(c.Request.Context(), tok)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidCredentials) {
				abort(c, http.StatusUnauthorized, "invalid token")
				return
			}
			abort(c, http.StatusInternalServerError, "internal error")
			return
		}
		c.Set(ctxUser, user)
		c.Set(ctxRole, string(user.Role))
		c.Next()
	}
}

// RequireAdmin gates the admin surface: a valid login token whose user is an
// admin.
func (a *Auth) RequireAdmin() gin.HandlerFunc {
	requireUser := a.RequireUser()
	return func(c *gin.Context) {
		requireUser(c)
		if c.IsAborted() {
			return
		}
		if userOf(c).Role != domain.RoleAdmin {
			abort(c, http.StatusForbidden, "admin required")
		}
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

// RequireHostControl accepts a logged-in user who owns the session (or is an
// admin) or the session's own host token, so a session can be closed from the
// desktop without holding every session's token.
func (a *Auth) RequireHostControl() gin.HandlerFunc {
	hostToken := a.RequireHostToken()
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			abort(c, http.StatusBadRequest, "invalid session id")
			return
		}
		if bearer(c) == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}
		if a.userHostAccess(c, id) {
			return
		}
		hostToken(c)
	}
}

// RequireSessionAccess accepts the session's host token (host), its session
// token (guest), or a logged-in user who owns the session (or is an admin) for
// read and guest-scoped operations.
func (a *Auth) RequireSessionAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			abort(c, http.StatusBadRequest, "invalid session id")
			return
		}
		tok := bearer(c)
		if tok == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}
		if a.userHostAccess(c, id) {
			return
		}
		hash, err := a.repo.HostTokenHash(c.Request.Context(), id)
		if err != nil {
			a.failSession(c, err)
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

// userHostAccess grants host access when the bearer is a user token belonging
// to an admin or to the session's owner. It reports whether it handled the
// request (allowed or refused); false means the bearer is not a user token, so
// the caller falls back to the session's own host and session tokens.
func (a *Auth) userHostAccess(c *gin.Context, id int64) bool {
	user, err := a.authz.Validate(c.Request.Context(), bearer(c))
	if err != nil {
		return false
	}
	if user.Role != domain.RoleAdmin {
		sess, serr := a.sessions.Get(c.Request.Context(), id)
		if serr != nil {
			a.failSession(c, serr)
			return true
		}
		if sess.OwnerID != user.ID {
			abort(c, http.StatusForbidden, "not your session")
			return true
		}
	}
	c.Set(ctxUser, user)
	c.Set(ctxRole, roleHost)
	c.Set(ctxSessionID, id)
	c.Next()
	return true
}

// RequireUserOrSessionToken accepts a logged-in user of any role or any valid
// session token, since search is not scoped to a single session in the route.
func (a *Auth) RequireUserOrSessionToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := bearer(c)
		if tok == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}
		if user, err := a.authz.Validate(c.Request.Context(), tok); err == nil {
			c.Set(ctxUser, user)
			c.Set(ctxRole, string(user.Role))
			c.Next()
			return
		}
		if _, err := a.repo.GetBySessionToken(c.Request.Context(), tok); err != nil {
			abort(c, http.StatusForbidden, "valid token required")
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

func userOf(c *gin.Context) domain.User {
	v, _ := c.Get(ctxUser)
	u, _ := v.(domain.User)
	return u
}
