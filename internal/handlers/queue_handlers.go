package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/internal/domain"
	"github.com/caioeverest/orpheus/internal/usecase"
)

func (r *Router) listQueue(c *gin.Context) {
	items, err := r.queue.List(c.Request.Context(), sessionIDOf(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	out := make([]queueItemResponse, 0, len(items))
	for _, it := range items {
		out = append(out, toQueueItemResponse(it))
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

func (r *Router) appendQueue(c *gin.Context) {
	var req addQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.VideoID == "" {
		abort(c, http.StatusBadRequest, "missing videoId")
		return
	}

	sessionID := sessionIDOf(c)
	sess, err := r.sessions.Get(c.Request.Context(), sessionID)
	if err != nil {
		r.fail(c, err)
		return
	}
	if !sess.Active() {
		abort(c, http.StatusConflict, "session ended")
		return
	}

	var guestID *int64
	if roleOf(c) == roleGuest {
		guest, err := r.guests.Resolve(c.Request.Context(), sessionID, req.DeviceUUID)
		if err != nil {
			r.fail(c, err)
			return
		}
		guestID = &guest.ID
	}

	item, err := r.queue.Add(c.Request.Context(), sessionID, usecase.AddInput{
		VideoID:    req.VideoID,
		Title:      req.Title,
		Artist:     req.Artist,
		ArtworkURL: req.ArtworkURL,
		SingerName: req.SingerName,
		GuestID:    guestID,
	})
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toQueueItemResponse(item))
}

func (r *Router) patchQueueItem(c *gin.Context) {
	id, ok := itemID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid item id")
		return
	}
	var req renameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid request body")
		return
	}
	act, err := r.actorFor(c, req.DeviceUUID)
	if err != nil {
		r.fail(c, err)
		return
	}
	item, err := r.queue.RenameSingerAs(c.Request.Context(), sessionIDOf(c), id, act, req.SingerName)
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toQueueItemResponse(item))
}

func (r *Router) deleteQueueItem(c *gin.Context) {
	id, ok := itemID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid item id")
		return
	}
	act, err := r.actorFor(c, c.Query("deviceUuid"))
	if err != nil {
		r.fail(c, err)
		return
	}
	if err := r.queue.RemoveAs(c.Request.Context(), sessionIDOf(c), id, act); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) reorderQueue(c *gin.Context) {
	var req reorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := r.queue.Reorder(c.Request.Context(), sessionIDOf(c), req.OrderedIDs); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) shuffleQueue(c *gin.Context) {
	if err := r.queue.FairShuffle(c.Request.Context(), sessionIDOf(c)); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) playQueueItem(c *gin.Context) {
	r.setItemStatus(c, domain.StatusPlaying)
}

func (r *Router) skipQueueItem(c *gin.Context) {
	r.setItemStatus(c, domain.StatusSkipped)
}

func (r *Router) setItemStatus(c *gin.Context, status domain.QueueStatus) {
	id, ok := itemID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid item id")
		return
	}
	if err := r.queue.SetStatus(c.Request.Context(), id, status); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) scoreQueueItem(c *gin.Context) {
	id, ok := itemID(c)
	if !ok {
		abort(c, http.StatusBadRequest, "invalid item id")
		return
	}
	var req scoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := r.queue.RecordScore(c.Request.Context(), sessionIDOf(c), id, req.Score); err != nil {
		r.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) actorFor(c *gin.Context, deviceUUID string) (usecase.Actor, error) {
	if roleOf(c) == roleHost {
		return usecase.Actor{IsHost: true}, nil
	}
	guest, err := r.guests.Resolve(c.Request.Context(), sessionIDOf(c), deviceUUID)
	if err != nil {
		return usecase.Actor{}, err
	}
	return usecase.Actor{GuestID: &guest.ID}, nil
}
