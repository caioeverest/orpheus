// Package app is the Wails v3 delivery adapter for the cloud-thin desktop
// player. It exposes only host-local concerns to the frontend: the loopback
// embed origin, app/window chrome, and the active cloud session credentials
// shared across the presenter/play windows. The queue, search, sessions, and
// scoring all live in the cloud backend and are reached over HTTP/SSE from the
// frontend; this service holds no business logic.
package app

import (
	"sync"

	"github.com/caioeverest/orpheus/internal/buildinfo"
	"github.com/caioeverest/orpheus/orpheu/embed"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// HostSession is the cloud session the desktop host created, shared between the
// presenter and play windows so both drive the same session.
type HostSession struct {
	SessionID    int64  `json:"sessionId"`
	SessionToken string `json:"sessionToken"`
	HostToken    string `json:"hostToken"`
	QRURL        string `json:"qrUrl"`
}

type App struct {
	build   buildinfo.Info
	icons   IconAssets
	embed   *embed.Server
	updates *desktopUpdate

	muWin   sync.Mutex
	playWin *application.WebviewWindow

	muSess sync.RWMutex
	host   HostSession
}

func NewApp(build buildinfo.Info, icons IconAssets, embedSrv *embed.Server) *App {
	return &App{build: build, icons: icons, embed: embedSrv}
}

// EmbedBaseURL is the loopback origin that serves the YouTube embed page.
func (a *App) EmbedBaseURL() string { return a.embed.BaseURL() }

func (a *App) OSTTracks() []string { return a.embed.Tracks() }

func (a *App) Version() buildinfo.Info { return a.build }

func (a *App) Ping() string { return "pong" }

func (a *App) SetHostSession(s HostSession) {
	a.muSess.Lock()
	a.host = s
	a.muSess.Unlock()
}

func (a *App) HostSession() HostSession {
	a.muSess.RLock()
	defer a.muSess.RUnlock()
	return a.host
}

func (a *App) ClearHostSession() {
	a.muSess.Lock()
	a.host = HostSession{}
	a.muSess.Unlock()
}
