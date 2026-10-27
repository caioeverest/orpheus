// Package cmd wires the cobra command tree for the headless Orpheus cloud
// server binary (the `server` build tag entrypoint).
package cmd

import (
	"fmt"
	"os"

	"github.com/caioeverest/orpheus/internal/buildinfo"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "orpheus-server",
	Short: "Orpheus cloud backend",
	Long:  "Orpheus cloud backend — the headless HTTP server that owns search, sessions, and the karaoke queue.",
}

func init() {
	rootCmd.Version = buildinfo.New().String()
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
