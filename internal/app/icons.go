package app

import (
	"context"

	"github.com/caioeverest/orpheus/internal/domain"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type IconAssets map[string][]byte

func (a *App) SetAppIcon(choice string) (domain.Settings, error) {
	s, err := a.settings.Get(context.Background())
	if err != nil {
		return domain.Settings{}, err
	}
	s.IconChoice = choice
	saved, err := a.settings.Save(context.Background(), s)
	if err != nil {
		return domain.Settings{}, err
	}
	a.applyIcon(saved.IconChoice)
	return saved, nil
}

func (a *App) ApplyStoredIcon() error {
	s, err := a.settings.Get(context.Background())
	if err != nil {
		return err
	}
	a.applyIcon(s.IconChoice)
	return nil
}

func (a *App) applyIcon(choice string) {
	img := a.icons[choice]
	if len(img) == 0 {
		return
	}
	if running := application.Get(); running != nil {
		running.SetIcon(img)
	}
}
