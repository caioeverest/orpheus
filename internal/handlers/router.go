package handlers

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/realtime"
	"github.com/caioeverest/orpheus/internal/serverconfig"
	"github.com/caioeverest/orpheus/internal/usecase"
)

type Router struct {
	cfg         serverconfig.Config
	auth        *Auth
	sessions    *usecase.CloudSession
	queue       *usecase.ManageQueue
	guests      *usecase.ManageGuest
	search      *usecase.SearchSongs
	leaderboard *usecase.GetLeaderboard
	push        *usecase.ManagePush
	hub         *realtime.Hub
	log         *zap.Logger
}

func NewRouter(
	cfg serverconfig.Config,
	authz *Auth,
	sessions *usecase.CloudSession,
	queue *usecase.ManageQueue,
	guests *usecase.ManageGuest,
	search *usecase.SearchSongs,
	leaderboard *usecase.GetLeaderboard,
	push *usecase.ManagePush,
	hub *realtime.Hub,
	log *zap.Logger,
) *Router {
	return &Router{
		cfg:         cfg,
		auth:        authz,
		sessions:    sessions,
		queue:       queue,
		guests:      guests,
		search:      search,
		leaderboard: leaderboard,
		push:        push,
		hub:         hub,
		log:         log,
	}
}

func (r *Router) Register(engine *gin.Engine) {
	engine.GET("/search", r.auth.RequireSearchAccess(), r.searchSongs)
	engine.GET("/api/vapid-public-key", r.vapidPublicKey)

	engine.POST("/sessions", r.auth.RequireHostKey(), r.createSession)
	engine.GET("/sessions", r.auth.RequireHostKey(), r.listSessions)

	s := engine.Group("/sessions/:id")
	{
		s.GET("", r.auth.RequireSessionAccess(), r.getSession)
		s.GET("/events", r.auth.RequireSessionAccess(), r.streamEvents)
		s.POST("/end", r.auth.RequireHostControl(), r.endSession)

		s.POST("/guests", r.auth.RequireSessionAccess(), r.joinGuest)
		s.POST("/guests/:guest/push", r.auth.RequireSessionAccess(), r.subscribePush)

		s.GET("/queue", r.auth.RequireSessionAccess(), r.listQueue)
		s.POST("/queue", r.auth.RequireSessionAccess(), r.appendQueue)
		s.PATCH("/queue/:item", r.auth.RequireSessionAccess(), r.patchQueueItem)
		s.DELETE("/queue/:item", r.auth.RequireSessionAccess(), r.deleteQueueItem)

		s.POST("/queue/reorder", r.auth.RequireHostToken(), r.reorderQueue)
		s.POST("/queue/shuffle", r.auth.RequireHostToken(), r.shuffleQueue)
		s.POST("/queue/:item/play", r.auth.RequireHostToken(), r.playQueueItem)
		s.POST("/queue/:item/skip", r.auth.RequireHostToken(), r.skipQueueItem)
		s.POST("/queue/:item/score", r.auth.RequireHostToken(), r.scoreQueueItem)

		s.GET("/leaderboard", r.auth.RequireSessionAccess(), r.getLeaderboard)
	}
}
