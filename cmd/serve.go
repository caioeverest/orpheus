package cmd

import (
	"github.com/spf13/cobra"
	"go.uber.org/fx"

	"github.com/caioeverest/orpheus/eurydice/app"
)

func init() {
	rootCmd.AddCommand(serveCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Orpheus HTTP server",
	Run: func(_ *cobra.Command, _ []string) {
		fx.New(
			fx.NopLogger,
			app.Module,
		).Run()
	},
}
