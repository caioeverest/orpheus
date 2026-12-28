package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/caioeverest/orpheus/internal/domain"
)

func (r *Router) createSession(c *gin.Context) {
	var req createSessionRequest
	_ = c.ShouldBindJSON(&req)
	creds, err := r.sessions.Create(c.Request.Context(), req.Locale, userOf(c).ID)
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, createSessionResponse{
		SessionID:    creds.Session.ID,
		SessionToken: creds.SessionToken,
		HostToken:    creds.HostToken,
		QRURL:        r.cfg.PublicURL + "/s/" + creds.SessionToken,
	})
}

func (r *Router) getSession(c *gin.Context) {
	sess, err := r.sessions.Get(c.Request.Context(), sessionIDOf(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toSessionResponse(sess))
}

func (r *Router) endSession(c *gin.Context) {
	sess, err := r.sessions.End(c.Request.Context(), sessionIDOf(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toSessionResponse(sess))
}

func (r *Router) listSessions(c *gin.Context) {
	var after *domain.SessionCursor
	if tok := c.Query("cursor"); tok != "" {
		cur, err := domain.DecodeSessionCursor(tok)
		if err != nil {
			abort(c, http.StatusBadRequest, "invalid cursor")
			return
		}
		after = &cur
	}

	actor := userOf(c)
	var ownerID int64
	if actor.Role != domain.RoleAdmin {
		ownerID = actor.ID
	}

	page, err := r.sessions.ListSummaries(c.Request.Context(), after, queryLimit(c), ownerID)
	if err != nil {
		r.fail(c, err)
		return
	}

	resp := summaryPageResponse{Sessions: make([]summaryResponse, 0, len(page.Summaries))}
	for _, s := range page.Summaries {
		resp.Sessions = append(resp.Sessions, summaryResponse{
			ID:         s.ID,
			StartedAt:  s.StartedAt,
			EndedAt:    s.EndedAt,
			Active:     s.Active(),
			SongCount:  s.SongCount,
			DoneCount:  s.DoneCount,
			GuestCount: s.GuestCount,
			Owner:      s.OwnerUsername,
		})
	}
	if page.Next != nil {
		resp.NextCursor = domain.EncodeSessionCursor(*page.Next)
	}
	c.JSON(http.StatusOK, resp)
}
