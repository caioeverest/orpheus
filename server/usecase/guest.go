package usecase

import (
	"context"
	"strings"

	"github.com/caioeverest/orpheus/internal/domain"
)

type ManageGuest struct {
	guests   domain.GuestRepository
	queue    domain.QueueRepository
	notifier domain.Notifier
}

func NewManageGuest(
	guests domain.GuestRepository, queue domain.QueueRepository, notifier domain.Notifier,
) *ManageGuest {
	return &ManageGuest{guests: guests, queue: queue, notifier: notifier}
}

func (m *ManageGuest) Join(
	ctx context.Context, sessionID int64, deviceUUID, name string,
) (domain.Guest, error) {
	deviceUUID = strings.TrimSpace(deviceUUID)
	name = strings.TrimSpace(name)
	if deviceUUID == "" || name == "" {
		return domain.Guest{}, domain.ErrValidation
	}
	existing, err := m.guests.ListBySession(ctx, sessionID)
	if err != nil {
		return domain.Guest{}, err
	}
	for _, g := range existing {
		if g.DeviceUUID != deviceUUID && strings.EqualFold(g.Name, name) {
			return domain.Guest{}, domain.ErrGuestNameTaken
		}
	}
	g, err := m.guests.Upsert(ctx, sessionID, deviceUUID, name)
	if err != nil {
		return domain.Guest{}, err
	}
	// A host may have queued songs for this name before the guest joined;
	// attributing them here is best-effort and never fails the join.
	if n, cerr := m.queue.ClaimUnattributed(ctx, sessionID, g.ID, g.Name); cerr == nil && n > 0 {
		m.notifier.QueueChanged(sessionID)
	}
	return g, nil
}

func (m *ManageGuest) List(ctx context.Context, sessionID int64) ([]domain.Guest, error) {
	return m.guests.ListBySession(ctx, sessionID)
}

func (m *ManageGuest) Resolve(
	ctx context.Context, sessionID int64, deviceUUID string,
) (domain.Guest, error) {
	deviceUUID = strings.TrimSpace(deviceUUID)
	if deviceUUID == "" {
		return domain.Guest{}, domain.ErrValidation
	}
	return m.guests.Resolve(ctx, sessionID, deviceUUID)
}
