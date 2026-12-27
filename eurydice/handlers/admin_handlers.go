package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/internal/domain"
)

func (r *Router) adminStats(c *gin.Context) {
	stats, err := r.stats.For(c.Request.Context(), userOf(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	daily := make([]dailyActivityResponse, len(stats.Daily))
	for i, day := range stats.Daily {
		daily[i] = dailyActivityResponse(day)
	}
	c.JSON(http.StatusOK, statsResponse{
		Users:           stats.Users,
		Admins:          stats.Admins,
		Sessions:        stats.Sessions,
		ActiveSessions:  stats.ActiveSessions,
		Guests:          stats.Guests,
		Songs:           stats.Songs,
		SongsDone:       stats.SongsDone,
		SessionsLast7d:  stats.SessionsLast7d,
		SongsDoneLast7d: stats.SongsDoneLast7d,
		AverageScore:    stats.AverageScore,
		ScoredSongs:     stats.ScoredSongs,
		Daily:           daily,
	})
}

func (r *Router) adminListUsers(c *gin.Context) {
	users, err := r.users.List(c.Request.Context(), userOf(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	resp := usersResponse{Users: make([]userResponse, 0, len(users))}
	for _, u := range users {
		resp.Users = append(resp.Users, toUserResponse(u))
	}
	c.JSON(http.StatusOK, resp)
}

func (r *Router) adminCreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid body")
		return
	}
	user, err := r.users.Create(
		c.Request.Context(), userOf(c), req.Username, req.Password, domain.Role(req.Role))
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toUserResponse(user))
}

func (r *Router) adminSetRole(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid user id")
		return
	}
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid body")
		return
	}
	if err := r.users.SetRole(c.Request.Context(), userOf(c), id, domain.Role(req.Role)); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) adminTempPassword(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid user id")
		return
	}
	password, err := r.users.GenerateTempPassword(c.Request.Context(), userOf(c), id)
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, tempPasswordResponse{Password: password})
}

func (r *Router) adminResetPassword(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid user id")
		return
	}
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid body")
		return
	}
	if err := r.users.ResetPassword(c.Request.Context(), userOf(c), id, req.NewPassword); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) adminForceChange(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid user id")
		return
	}
	var req forceChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid body")
		return
	}
	if err := r.users.ForceChange(c.Request.Context(), userOf(c), id, req.Required); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
