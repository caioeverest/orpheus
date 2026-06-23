// Package guestweb embeds and serves the lean guest web app (the QR target)
// from the cloud server: the SPA at /s/{token}, its static assets under
// /guest/, and a JSON resolver that maps a session token to its numeric id so
// the app can call the id-keyed REST endpoints.
package guestweb

import (
	"embed"
	"io/fs"
)

// all:dist keeps a committed placeholder index.html so the Go build never
// breaks when the real guest bundle (built by `cd guest && npm run build`)
// is absent.
//
//go:embed all:dist
var distFS embed.FS

func assetsFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
