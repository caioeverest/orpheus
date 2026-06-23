//go:build server

// Command orpheus (server build) is the headless cloud backend entrypoint.
// Built with `-tags server` it carries no Wails/GUI dependencies and
// dispatches to the cobra command tree (serve, migrator).
package main

import "github.com/caioeverest/orpheus/cmd"

func main() {
	cmd.Execute()
}
