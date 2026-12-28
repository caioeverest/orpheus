// Package hades serves the admin panel and first-account setup.
package hades

import (
	"embed"
	"io/fs"
)

//go:embed web/index.html web/setup.html web/admin.css web/admin.js web/setup.js
var webFS embed.FS

func assetsFS() (fs.FS, error) {
	return fs.Sub(webFS, "web")
}
