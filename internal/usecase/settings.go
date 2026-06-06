package usecase

import (
	"context"

	"github.com/caioeverest/orpheus/internal/domain"
)

type ManageSettings struct {
	settings domain.SettingsRepository
}

func NewManageSettings(settings domain.SettingsRepository) *ManageSettings {
	return &ManageSettings{settings: settings}
}

func (m *ManageSettings) Get(ctx context.Context) (domain.Settings, error) {
	return m.settings.Get(ctx)
}

func (m *ManageSettings) Save(ctx context.Context, s domain.Settings) (domain.Settings, error) {
	s.Validate()
	if err := m.settings.Save(ctx, s); err != nil {
		return domain.Settings{}, err
	}
	return s, nil
}
