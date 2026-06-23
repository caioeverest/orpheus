package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (r *Router) getLeaderboard(c *gin.Context) {
	entries, err := r.leaderboard.For(c.Request.Context(), sessionIDOf(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	resp := leaderboardResponse{Entries: make([]leaderboardEntryResponse, 0, len(entries))}
	for _, e := range entries {
		resp.Entries = append(resp.Entries, leaderboardEntryResponse{
			SingerName:   e.SingerName,
			Songs:        e.Songs,
			TotalScore:   e.TotalScore,
			AverageScore: e.AverageScore,
		})
	}
	c.JSON(http.StatusOK, resp)
}
