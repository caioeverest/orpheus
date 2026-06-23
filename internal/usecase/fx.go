package usecase

import "go.uber.org/fx"

var Module = fx.Module(
	"usecase",
	fx.Provide(
		NewSearchSongs,
		NewManageSession,
		NewManageQueue,
		NewGetLeaderboard,
		NewManageSettings,
		NewCloudSession,
		NewManageGuest,
		NewManagePush,
	),
)
