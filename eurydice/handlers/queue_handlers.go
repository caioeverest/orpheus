package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/domain"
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

	actor, err := r.actorFor(c, req.DeviceUUID)
	if err != nil {
		r.fail(c, err)
		return
	}
	item, err := r.queue.Add(c.Request.Context(), sessionID, actor, usecase.AddInput{
		VideoID:           req.VideoID,
		Title:             req.Title,
		Artist:            req.Artist,
		ArtworkURL:        req.ArtworkURL,
		SingerName:        req.SingerName,
		GuestID:           req.GuestID,
		CompanionGuestIDs: req.CompanionGuestIDs,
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

func (r *Router) updatePlayback(status domain.QueueStatus) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := itemID(c)
		if !ok {
			return
		}
		var score *int
		if status == domain.StatusDone {
			var req scoreRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				abort(c, http.StatusBadRequest, "invalid request body")
				return
			}
			score = &req.Score
		}
		if err := r.queue.UpdatePlayback(c.Request.Context(), sessionIDOf(c), id, status, score); err != nil {
			r.fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (r *Router) actorFor(c *gin.Context, deviceUUID string) (usecase.Actor, error) {
	if roleOf(c) == roleHost {
		return usecase.Actor{IsHost: true}, nil
	}
	guest, err := r.guests.Resolve(c.Request.Context(), sessionIDOf(c), deviceUUID)
	if err != nil {
		return usecase.Actor{}, err
	}
	return usecase.Actor{Guest: &guest}, nil
}
