// Package cmd wires the cobra command tree for the headless Orpheus cloud
// server binary (the `server` build tag entrypoint).
package cmd

import (
	"os"

	"github.com/caioeverest/orpheus/internal/buildinfo"
	"github.com/spf13/cobra"
)

func Execute() {
	root := &cobra.Command{
		Use:     "orpheus-server",
		Short:   "Orpheus cloud backend",
		Version: buildinfo.New().String(),
	}
	root.AddCommand(serveCommand(), migratorCommand())
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
