package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/eurydice/config"
	"github.com/caioeverest/orpheus/eurydice/realtime"
	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/domain"
)

type Router struct {
	heartbeatInterval time.Duration
	cfg               config.Config
	auth              *Auth
	authz             *usecase.ManageAuth
	users             *usecase.ManageUsers
	stats             *usecase.GetSystemStats
	sessions          *usecase.ManageSession
	queue             *usecase.ManageQueue
	guests            *usecase.ManageGuest
	search            *usecase.SearchSongs
	leaderboard       *usecase.GetLeaderboard
	hub               *realtime.Hub
	log               *zap.Logger
}

func NewRouter(
	cfg config.Config,
	auth *Auth,
	authz *usecase.ManageAuth,
	users *usecase.ManageUsers,
	stats *usecase.GetSystemStats,
	sessions *usecase.ManageSession,
	queue *usecase.ManageQueue,
	guests *usecase.ManageGuest,
	search *usecase.SearchSongs,
	leaderboard *usecase.GetLeaderboard,
	hub *realtime.Hub,
	log *zap.Logger,
) *Router {
	return &Router{
		heartbeatInterval: 20 * time.Second,
		cfg:               cfg,
		auth:              auth,
		authz:             authz,
		users:             users,
		stats:             stats,
		sessions:          sessions,
		queue:             queue,
		guests:            guests,
		search:            search,
		leaderboard:       leaderboard,
		hub:               hub,
		log:               log,
	}
}

func (r *Router) Register(engine *gin.Engine) {
	engine.GET("/search", r.auth.RequireUserOrSessionToken(), r.searchSongs)

	engine.POST("/auth/login", r.login)
	engine.POST("/auth/logout", r.auth.RequireUser(), r.logout)
	engine.GET("/auth/me", r.auth.RequireUser(), r.me)
	engine.POST("/auth/change-password", r.auth.RequireUser(), r.changePassword)

	engine.POST("/sessions", r.auth.RequireUser(), r.createSession)
	engine.GET("/sessions", r.auth.RequireUser(), r.listSessions)

	admin := engine.Group("/admin/api", r.auth.RequireAdmin())
	{
		admin.GET("/stats", r.adminStats)
		admin.GET("/users", r.adminListUsers)
		admin.POST("/users", r.adminCreateUser)
		admin.PATCH("/users/:id/role", r.adminSetRole)
		admin.POST("/users/:id/temp-password", r.adminTempPassword)
		admin.POST("/users/:id/reset-password", r.adminResetPassword)
		admin.POST("/users/:id/force-change", r.adminForceChange)
	}

	s := engine.Group("/sessions/:id")
	{
		s.GET("", r.auth.RequireSessionAccess(), r.getSession)
		s.GET("/events", r.auth.RequireSessionAccess(), r.streamEvents)
		s.POST("/end", r.auth.RequireHostControl(), r.endSession)

		s.GET("/guests", r.auth.RequireSessionAccess(), r.listGuests)
		s.GET("/guests/me", r.auth.RequireSessionAccess(), r.resolveGuest)
		s.POST("/guests", r.auth.RequireSessionAccess(), r.joinGuest)

		s.GET("/queue", r.auth.RequireSessionAccess(), r.listQueue)
		s.POST("/queue", r.auth.RequireSessionAccess(), r.appendQueue)
		s.PATCH("/queue/:item", r.auth.RequireSessionAccess(), r.patchQueueItem)
		s.DELETE("/queue/:item", r.auth.RequireSessionAccess(), r.deleteQueueItem)

		s.POST("/queue/reorder", r.auth.RequireHostToken(), r.reorderQueue)
		s.POST("/queue/shuffle", r.auth.RequireHostToken(), r.shuffleQueue)
		s.POST("/queue/:item/play", r.auth.RequireHostToken(), r.updatePlayback(domain.StatusPlaying))
		s.POST("/queue/:item/skip", r.auth.RequireHostToken(), r.updatePlayback(domain.StatusSkipped))
		s.POST("/queue/:item/score", r.auth.RequireHostToken(), r.updatePlayback(domain.StatusDone))

		s.GET("/leaderboard", r.auth.RequireSessionAccess(), r.getLeaderboard)
	}
}
