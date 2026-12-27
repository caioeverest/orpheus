// Package guestweb serves the guest app and resolves session links.
package guestweb

import (
	"embed"
	"io/fs"
)

//go:embed dist
var distFS embed.FS

func assetsFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
