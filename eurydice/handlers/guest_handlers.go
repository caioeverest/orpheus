package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (r *Router) joinGuest(c *gin.Context) {
	var req joinGuestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid request body")
		return
	}
	guest, err := r.guests.Join(c.Request.Context(), sessionIDOf(c), req.DeviceUUID, req.Name)
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, guestResponse{
		ID:         guest.ID,
		Name:       guest.Name,
		DeviceUUID: guest.DeviceUUID,
	})
}
