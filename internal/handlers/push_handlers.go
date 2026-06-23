package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/internal/usecase"
)

// vapidPublicKey exposes the server's VAPID public key so the guest app can
// create a PushSubscription. It is public by design (the key is not a secret).
func (r *Router) vapidPublicKey(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"key": r.cfg.VAPIDPublic})
}

func (r *Router) subscribePush(c *gin.Context) {
	guestID, err := strconv.ParseInt(c.Param("guest"), 10, 64)
	if err != nil || guestID <= 0 {
		abort(c, http.StatusBadRequest, "invalid guest id")
		return
	}
	var req pushSubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := r.push.Subscribe(c.Request.Context(), sessionIDOf(c), guestID, req.DeviceUUID,
		usecase.PushSubscriptionInput{
			Endpoint: req.Endpoint,
			P256dh:   req.Keys.P256dh,
			Auth:     req.Keys.Auth,
		}); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
