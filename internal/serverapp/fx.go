// Package serverapp is the fx composition root for the headless cloud
// server: config -> logger -> db -> http handlers.
package serverapp

import (
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/internal/buildinfo"
	"github.com/caioeverest/orpheus/internal/config"
	"github.com/caioeverest/orpheus/internal/guestweb"
	"github.com/caioeverest/orpheus/internal/handlers"
	"github.com/caioeverest/orpheus/internal/httpserver"
	"github.com/caioeverest/orpheus/internal/metadata"
	"github.com/caioeverest/orpheus/internal/push"
	"github.com/caioeverest/orpheus/internal/realtime"
	"github.com/caioeverest/orpheus/internal/repository/postgres"
	"github.com/caioeverest/orpheus/internal/serverconfig"
	"github.com/caioeverest/orpheus/internal/serverdb"
	"github.com/caioeverest/orpheus/internal/serverlog"
	"github.com/caioeverest/orpheus/internal/tools"
	"github.com/caioeverest/orpheus/internal/usecase"
)

var Module = fx.Options(
	serverconfig.Module,
	serverlog.Module,
	buildinfo.Module,
	config.Module,
	serverdb.Module,
	postgres.Module,
	tools.Module,
	metadata.Module,
	push.Module,
	realtime.Module,
	usecase.Module,
	httpserver.Module,
	handlers.Module,
	guestweb.Module,
)
