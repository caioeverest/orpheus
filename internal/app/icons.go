package app

import "github.com/wailsapp/wails/v3/pkg/application"

type IconAssets map[string][]byte

// ApplyIcon swaps the running app icon to the named choice; the choice itself
// is persisted by the frontend (localStorage), so this only performs the
// native side effect.
func (a *App) ApplyIcon(choice string) {
	img := a.icons[choice]
	if len(img) == 0 {
		return
	}
	if running := application.Get(); running != nil {
		running.SetIcon(img)
	}
}
