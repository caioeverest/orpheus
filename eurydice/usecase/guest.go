package usecase

import (
	"context"
	"strings"

	"github.com/caioeverest/orpheus/internal/domain"
)

type ManageGuest struct {
	guests domain.GuestRepository
}

func NewManageGuest(guests domain.GuestRepository) *ManageGuest {
	return &ManageGuest{guests: guests}
}

func (m *ManageGuest) Join(
	ctx context.Context, sessionID int64, deviceUUID, name string,
) (domain.Guest, error) {
	deviceUUID = strings.TrimSpace(deviceUUID)
	name = strings.TrimSpace(name)
	if deviceUUID == "" || name == "" {
		return domain.Guest{}, domain.ErrValidation
	}
	return m.guests.Upsert(ctx, sessionID, deviceUUID, name)
}

// List returns every guest who joined the session, oldest first.
func (m *ManageGuest) List(ctx context.Context, sessionID int64) ([]domain.Guest, error) {
	return m.guests.ListBySession(ctx, sessionID)
}

// Resolve looks up the guest behind a device UUID for an existing session.
func (m *ManageGuest) Resolve(
	ctx context.Context, sessionID int64, deviceUUID string,
) (domain.Guest, error) {
	deviceUUID = strings.TrimSpace(deviceUUID)
	if deviceUUID == "" {
		return domain.Guest{}, domain.ErrValidation
	}
	g, err := m.guests.Resolve(ctx, sessionID, deviceUUID)
	if err != nil {
		return domain.Guest{}, err
	}
	return g, nil
}
