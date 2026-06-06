package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/caioeverest/orpheus/internal/domain"
)

type SettingsRepo struct {
	db *DB
}

func NewSettingsRepo(db *DB) *SettingsRepo {
	return &SettingsRepo{db: db}
}

func (r *SettingsRepo) Get(ctx context.Context) (domain.Settings, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT gap_seconds, countdown_seconds, preload_count, end_trim_seconds, display_mode, icon_choice, locale FROM settings WHERE id = 1`)
	var s domain.Settings
	err := row.Scan(&s.GapSeconds, &s.CountdownSeconds, &s.PreloadCount, &s.EndTrimSeconds, &s.DisplayMode, &s.IconChoice, &s.Locale)
	if errors.Is(err, sql.ErrNoRows) {
		s = domain.DefaultSettings()
		if saveErr := r.Save(ctx, s); saveErr != nil {
			return domain.Settings{}, saveErr
		}
		return s, nil
	}
	if err != nil {
		return domain.Settings{}, fmt.Errorf("get settings: %w", err)
	}
	s.Validate()
	return s, nil
}

func (r *SettingsRepo) Save(ctx context.Context, s domain.Settings) error {
	s.Validate()
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO settings (id, gap_seconds, countdown_seconds, preload_count, end_trim_seconds, display_mode, icon_choice, locale)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			gap_seconds = excluded.gap_seconds,
			countdown_seconds = excluded.countdown_seconds,
			preload_count = excluded.preload_count,
			end_trim_seconds = excluded.end_trim_seconds,
			display_mode = excluded.display_mode,
			icon_choice = excluded.icon_choice,
			locale = excluded.locale`,
		s.GapSeconds, s.CountdownSeconds, s.PreloadCount, s.EndTrimSeconds, s.DisplayMode, s.IconChoice, s.Locale); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}
