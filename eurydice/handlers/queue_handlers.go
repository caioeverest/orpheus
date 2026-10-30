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

	var singer string
	var guestID *int64
	switch {
	case roleOf(c) == roleGuest:
		guest, err := r.guests.Resolve(c.Request.Context(), sessionID, req.DeviceUUID)
		if err != nil {
			r.fail(c, err)
			return
		}
		guestID = &guest.ID
		singer = req.SingerName
		if singer == "" {
			singer = guest.Name
		}
	case req.GuestID != nil:
		guest, err := r.guestByID(c, sessionID, *req.GuestID)
		if err != nil {
			r.fail(c, err)
			return
		}
		guestID = &guest.ID
		singer = guest.Name
	default:
		singer = req.SingerName
	}

	companions, err := r.companionSingers(c, sessionID, guestID, req.CompanionGuestIDs)
	if err != nil {
		r.fail(c, err)
		return
	}
	companionIDs := make([]int64, 0, len(companions))
	singers := make([]string, 0, len(companions)+1)
	if singer != "" {
		singers = append(singers, singer)
	}
	for _, g := range companions {
		companionIDs = append(companionIDs, g.ID)
		singers = append(singers, g.Name)
	}

	item, err := r.queue.Add(c.Request.Context(), sessionID, usecase.AddInput{
		VideoID:           req.VideoID,
		Title:             req.Title,
		Artist:            req.Artist,
		ArtworkURL:        req.ArtworkURL,
		SingerName:        domain.JoinSingers(singers),
		GuestID:           guestID,
		CompanionGuestIDs: companionIDs,
	})
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toQueueItemResponse(item))
}

// guestByID loads a guest and hides guests belonging to another session as
// missing.
func (r *Router) guestByID(c *gin.Context, sessionID, id int64) (domain.Guest, error) {
	g, err := r.guests.Get(c.Request.Context(), id)
	if err != nil {
		return domain.Guest{}, err
	}
	if g.SessionID != sessionID {
		return domain.Guest{}, domain.ErrGuestNotFound
	}
	return g, nil
}

// companionSingers validates the extra singers sharing a song: each must belong
// to the session, repeats and the primary singer are dropped, and no song may
// exceed domain.MaxSingers performers.
func (r *Router) companionSingers(
	c *gin.Context, sessionID int64, primaryID *int64, ids []int64,
) ([]domain.Guest, error) {
	seen := make(map[int64]bool, len(ids)+1)
	if primaryID != nil {
		seen[*primaryID] = true
	}
	out := make([]domain.Guest, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		g, err := r.guestByID(c, sessionID, id)
		if err != nil {
			return nil, err
		}
		seen[id] = true
		out = append(out, g)
	}
	if len(out) > domain.MaxSingers-1 {
		return nil, domain.ErrValidation
	}
	return out, nil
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
