// Package httpserver hosts the gin HTTP engine for the cloud server and its
// graceful fx lifecycle.
package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/server/config"
)

const shutdownTimeout = 10 * time.Second

type Server struct {
	engine *gin.Engine
	http   *http.Server
	log    *zap.Logger
}

func NewServer(cfg config.Config, log *zap.Logger) *Server {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	if cfg.HadesHost != "" {
		engine.Use(routeSites(cfg.GuestHost, cfg.HadesHost))
	}
	engine.Use(cors())

	return &Server{
		engine: engine,
		http: &http.Server{
			Addr:              cfg.Addr(),
			Handler:           engine,
			ReadHeaderTimeout: 10 * time.Second,
		},
		log: log,
	}
}

func (s *Server) Engine() *gin.Engine { return s.engine }

func (s *Server) Start() error {
	s.log.Info("http listening", zap.String("addr", s.http.Addr))
	if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return s.http.Shutdown(ctx)
}
