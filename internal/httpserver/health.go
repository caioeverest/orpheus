package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/buildinfo"
)

type HealthHandler struct {
	pool *pgxpool.Pool
	info buildinfo.Info
}

func NewHealthHandler(pool *pgxpool.Pool, info buildinfo.Info) *HealthHandler {
	return &HealthHandler{pool: pool, info: info}
}

func (h *HealthHandler) Register(engine *gin.Engine) {
	engine.GET("/healthz", h.healthz)
}

func (h *HealthHandler) healthz(c *gin.Context) {
	db := "ok"
	if err := h.pool.Ping(c.Request.Context()); err != nil {
		db = "unreachable"
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"db":      db,
		"mode":    h.info.Mode,
		"version": h.info.Version,
	})
}
