package app

import (
	"context"
	"debug/buildinfo"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

type desktopUpdate struct {
	engine     *updater.Updater
	checked    chan struct{}
	version    string
	installing atomic.Bool
}

// ServiceStartup checks GitHub once without delaying the presenter window.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	if a.build.Mode != "production" {
		return nil
	}
	if runtime.GOOS == "darwin" {
		exe, err := os.Executable()
		if err != nil || !strings.HasSuffix(exe, ".app/Contents/MacOS/orpheus") {
			return nil
		}
	}
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("invalid release redirect")
		}
		return nil
	}}
	engine := application.Get().Updater
	if err := engine.Init(updater.Config{
		CurrentVersion: a.build.Version,
		Providers:      []updater.Provider{releases{client}},
	}); err != nil {
		log.Printf("initialize updater: %v", err)
		return nil
	}
	a.updates = &desktopUpdate{engine: engine, checked: make(chan struct{})}
	go a.updates.check(ctx)
	return nil
}

func (u *desktopUpdate) check(ctx context.Context) {
	defer close(u.checked)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	release, err := u.engine.Check(ctx)
	if err != nil {
		log.Print("Could not check for Orpheu updates")
		return
	}
	if release != nil {
		u.version = release.Version
	}
}

// AvailableUpdate waits for the single startup check, even when the webview
// mounts after Wails has already delivered the update event.
func (a *App) AvailableUpdate(ctx context.Context) string {
	if a.updates == nil {
		return ""
	}
	select {
	case <-ctx.Done():
		return ""
	case <-a.updates.checked:
		return a.updates.version
	}
}

// InstallUpdate only installs the release selected by the startup check.
func (a *App) InstallUpdate(ctx context.Context) error {
	if a.AvailableUpdate(ctx) == "" {
		return errors.New("no update available")
	}
	u := a.updates
	if !u.installing.CompareAndSwap(false, true) {
		return updater.ErrDownloadInProgress
	}
	if err := u.install(ctx); err != nil {
		u.installing.Store(false)
		return err
	}
	return nil
}

func (u *desktopUpdate) install(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if err := u.engine.DownloadAndInstall(ctx); err != nil {
		return errors.New("could not download or verify the update")
	}
	if err := validateUpdate(u.engine.DownloadedPath()); err != nil {
		return err
	}
	if err := u.engine.Restart(ctx); err != nil {
		return errors.New("could not restart for the update")
	}
	return nil
}

func validateUpdate(path string) error {
	if runtime.GOOS == "darwin" {
		path = filepath.Join(path, "Contents", "MacOS", "orpheus")
	}
	info, err := buildinfo.ReadFile(path)
	if err != nil || info.Path != repository {
		return errors.New("not an Orpheu executable")
	}
	var platform, arch, tags string
	for _, setting := range info.Settings {
		switch setting.Key {
		case "GOOS":
			platform = setting.Value
		case "GOARCH":
			arch = setting.Value
		case "-tags":
			tags = setting.Value
		}
	}
	if platform != runtime.GOOS || arch != runtime.GOARCH || tags != "production" {
		return errors.New("incompatible Orpheu executable")
	}
	return nil
}
