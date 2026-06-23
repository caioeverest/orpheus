package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func (r *Router) searchSongs(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		abort(c, http.StatusBadRequest, "missing query")
		return
	}
	results, err := r.search.Search(c.Request.Context(), q, searchLimit(c))
	if err != nil {
		r.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toSearchResponse(results))
}
