// Package adminweb embeds and serves the server-side admin panel: a small
// hand-written HTML/CSS/JS app at /admin that talks to the same REST API the
// desktop client uses, authenticated with an admin login token.
package adminweb

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

func assetsFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
