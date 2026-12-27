// Package adminweb serves the admin panel and first-account setup.
package adminweb

import (
	"embed"
	"io/fs"
)

//go:embed dist/index.html dist/setup.html dist/admin.css dist/admin.js dist/setup.js
var distFS embed.FS

func assetsFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
