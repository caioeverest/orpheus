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
	c.JSON(http.StatusOK, toGuestResponse(guest))
}

func (r *Router) listGuests(c *gin.Context) {
	guests, err := r.guests.List(c.Request.Context(), sessionIDOf(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	out := guestListResponse{Guests: make([]guestResponse, 0, len(guests))}
	for _, g := range guests {
		out.Guests = append(out.Guests, toGuestResponse(g))
	}
	c.JSON(http.StatusOK, out)
}
