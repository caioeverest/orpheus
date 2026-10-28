package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (r *Router) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid body")
		return
	}
	user, token, err := r.authz.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, loginResponse{Token: token, User: toUserResponse(user)})
}

func (r *Router) logout(c *gin.Context) {
	if err := r.authz.Logout(c.Request.Context(), bearer(c)); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) me(c *gin.Context) {
	c.JSON(http.StatusOK, meResponse{User: toUserResponse(userOf(c))})
}

func (r *Router) changePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid body")
		return
	}
	err := r.authz.ChangePassword(c.Request.Context(), userOf(c).ID, req.OldPassword, req.NewPassword)
	if err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
