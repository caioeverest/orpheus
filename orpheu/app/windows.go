package app

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type ScreenInfo struct {
	Index     int
	Name      string
	IsPrimary bool
	X         int
	Y         int
	Width     int
	Height    int
}

func (a *App) Screens() []ScreenInfo {
	wa := application.Get()
	if wa == nil {
		return nil
	}
	screens := wa.Screen.GetAll()
	out := make([]ScreenInfo, 0, len(screens))
	for i, s := range screens {
		out = append(out, ScreenInfo{
			Index:     i,
			Name:      s.Name,
			IsPrimary: s.IsPrimary,
			X:         s.Bounds.X,
			Y:         s.Bounds.Y,
			Width:     s.Bounds.Width,
			Height:    s.Bounds.Height,
		})
	}
	return out
}

func secondaryScreen() *application.Screen {
	wa := application.Get()
	if wa == nil {
		return nil
	}
	for _, s := range wa.Screen.GetAll() {
		if !s.IsPrimary {
			return s
		}
	}
	return nil
}

func (a *App) OpenPlayWindow() error {
	a.muWin.Lock()
	defer a.muWin.Unlock()
	if a.playWin != nil {
		a.playWin.Focus()
		return nil
	}
	wa := application.Get()
	if wa == nil {
		return errors.New("application not running")
	}

	opts := application.WebviewWindowOptions{
		Title:            "Orpheus — Now Playing",
		Width:            1280,
		Height:           720,
		URL:              "/play",
		BackgroundColour: application.NewRGB(0, 0, 0),
	}
	sec := secondaryScreen()
	if sec != nil {
		opts.X = sec.Bounds.X
		opts.Y = sec.Bounds.Y
	}

	win := wa.Window.NewWithOptions(opts)
	win.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		a.muWin.Lock()
		a.playWin = nil
		a.muWin.Unlock()
	})
	if sec != nil {
		win.SetPosition(sec.Bounds.X, sec.Bounds.Y)
		win.Fullscreen()
	}
	a.playWin = win
	return nil
}

func (a *App) ClosePlayWindow() error {
	a.muWin.Lock()
	win := a.playWin
	a.playWin = nil
	a.muWin.Unlock()
	if win != nil {
		win.Close()
	}
	return nil
}

// ApplyDisplayMode resolves "auto" against the connected screens and opens or
// closes the play window to match, returning the effective mode.
func (a *App) ApplyDisplayMode(mode string) (string, error) {
	effective := mode
	if mode == "" || mode == "auto" {
		if secondaryScreen() != nil {
			effective = "dual"
		} else {
			effective = "single"
		}
	}
	if effective == "dual" {
		if err := a.OpenPlayWindow(); err != nil {
			return "", err
		}
		return "dual", nil
	}
	if err := a.ClosePlayWindow(); err != nil {
		return "", err
	}
	return "single", nil
}
