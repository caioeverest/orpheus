// Package app is the fx composition root for the headless cloud
// server: config -> logger -> db -> http handlers.
package app

import (
	"time"

	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/eurydice"
	"github.com/caioeverest/orpheus/hades"
	"github.com/caioeverest/orpheus/internal/buildinfo"
	"github.com/caioeverest/orpheus/server/config"
	"github.com/caioeverest/orpheus/server/db"
	"github.com/caioeverest/orpheus/server/handlers"
	"github.com/caioeverest/orpheus/server/httpserver"
	"github.com/caioeverest/orpheus/server/log"
	"github.com/caioeverest/orpheus/server/metadata"
	"github.com/caioeverest/orpheus/server/paths"
	"github.com/caioeverest/orpheus/server/realtime"
	"github.com/caioeverest/orpheus/server/repository/postgres"
	"github.com/caioeverest/orpheus/server/tools"
	"github.com/caioeverest/orpheus/server/usecase"
)

var Module = fx.Options(
	fx.Supply(time.Now),
	config.Module,
	log.Module,
	buildinfo.Module,
	paths.Module,
	db.Module,
	postgres.Module,
	tools.Module,
	metadata.Module,
	realtime.Module,
	usecase.Module,
	httpserver.Module,
	handlers.Module,
	eurydice.Module,
	hades.Module,
)
