// Package app is the fx composition root for the headless cloud
// server: config -> logger -> db -> http handlers.
package app

import (
	"time"

	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/eurydice/adminweb"
	"github.com/caioeverest/orpheus/eurydice/config"
	"github.com/caioeverest/orpheus/eurydice/db"
	"github.com/caioeverest/orpheus/eurydice/guestweb"
	"github.com/caioeverest/orpheus/eurydice/handlers"
	"github.com/caioeverest/orpheus/eurydice/httpserver"
	"github.com/caioeverest/orpheus/eurydice/log"
	"github.com/caioeverest/orpheus/eurydice/metadata"
	"github.com/caioeverest/orpheus/eurydice/paths"
	"github.com/caioeverest/orpheus/eurydice/realtime"
	"github.com/caioeverest/orpheus/eurydice/repository/postgres"
	"github.com/caioeverest/orpheus/eurydice/tools"
	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/buildinfo"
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
	guestweb.Module,
	adminweb.Module,
)
