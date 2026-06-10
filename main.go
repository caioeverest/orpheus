// Command orpheus is a karaoke desktop application. It wires the
// clean-architecture layers with uber-go/fx and serves the UI through a Wails
// v3 webview, using separate windows for the presenter/play two-display setup.
package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/caioeverest/orpheus/internal/app"
	"github.com/caioeverest/orpheus/internal/buildinfo"
	"github.com/caioeverest/orpheus/internal/config"
	"github.com/caioeverest/orpheus/internal/domain"
	embedsrv "github.com/caioeverest/orpheus/internal/embed"
	"github.com/caioeverest/orpheus/internal/metadata"
	"github.com/caioeverest/orpheus/internal/repository"
	"github.com/caioeverest/orpheus/internal/tools"
	"github.com/caioeverest/orpheus/internal/usecase"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"go.uber.org/fx"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed frontend/public/icons/icon.png frontend/public/icons/icon_v2.png
var iconFS embed.FS

func spaAssets() http.Handler {
	index, err := fs.ReadFile(assets, "frontend/dist/index.html")
	if err != nil {
		log.Printf("read embedded index.html: %v", err)
	}
	return embedsrv.SPAFallback(application.AssetFileServerFS(assets), index)
}

func loadIcons() app.IconAssets {
	icons := app.IconAssets{}
	for _, key := range []string{domain.IconChoiceDefault, domain.IconChoiceV2} {
		if b, err := iconFS.ReadFile("frontend/public/icons/" + key + ".png"); err == nil {
			icons[key] = b
		}
	}
	return icons
}

//go:embed all:ost
var ostFS embed.FS

func loadOST() embedsrv.OSTFiles {
	sub, err := fs.Sub(ostFS, "ost")
	if err != nil {
		return embedsrv.OSTFiles{}
	}
	return embedsrv.OSTFiles{FS: sub}
}

func init() {
	application.RegisterEvent[int64](app.EventQueueChanged)
	application.RegisterEvent[int64](app.EventSessionChanged)
}

func main() {
	var bound *app.App

	fxApp := fx.New(
		fx.NopLogger,
		config.Module,
		buildinfo.Module,
		domain.Module,
		embedsrv.Module,
		repository.Module,
		tools.Module,
		metadata.Module,
		usecase.Module,
		app.Module,
		fx.Supply(loadIcons()),
		fx.Supply(loadOST()),
		fx.Populate(&bound),
	)

	startCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := fxApp.Start(startCtx); err != nil {
		log.Fatalf("failed to start application graph: %v", err)
	}

	if _, err := bound.StartSession(); err != nil {
		log.Printf("start session: %v", err)
	}

	wailsApp := application.New(application.Options{
		Name:        "Orpheus",
		Description: "Karaoke desktop app",
		Services: []application.Service{
			application.NewService(bound),
		},
		Assets: application.AssetOptions{
			Handler: spaAssets(),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	initW, initH := mainWindowSize(wailsApp)
	mainWin := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Orpheus",
		Width:            initW,
		Height:           initH,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(17, 24, 39),
		URL:              "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
	})

	// Once the window is shown, screens are available: size it to 60% of the
	// primary display's work area and center it.
	var sizeOnce sync.Once
	mainWin.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		sizeOnce.Do(func() {
			w, h := mainWindowSize(wailsApp)
			mainWin.SetSize(w, h)
			mainWin.Center()
		})
	})

	err := wailsApp.Run()

	stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer stopCancel()
	_ = fxApp.Stop(stopCtx)

	if err != nil {
		log.Fatal(err)
	}
}

// mainWindowSize returns 60% of the primary screen's work-area width and its
// full height, or a sensible fallback when the screen is not yet known.
func mainWindowSize(a *application.App) (int, int) {
	const fallbackW, fallbackH = 1280, 800
	screen := a.Screen.GetPrimary()
	if screen == nil {
		return fallbackW, fallbackH
	}
	w := int(float64(screen.WorkArea.Width) * 0.6)
	h := screen.WorkArea.Height
	if w <= 0 || h <= 0 {
		return fallbackW, fallbackH
	}
	return w, h
}
