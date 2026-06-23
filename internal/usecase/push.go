package usecase

import (
	"context"
	"strings"

	"github.com/caioeverest/orpheus/internal/domain"
)

type ManagePush struct {
	guests domain.GuestRepository
	subs   domain.PushSubscriptionRepository
}

func NewManagePush(
	guests domain.GuestRepository, subs domain.PushSubscriptionRepository,
) *ManagePush {
	return &ManagePush{guests: guests, subs: subs}
}

// PushSubscriptionInput is the browser PushSubscription a guest opted into.
type PushSubscriptionInput struct {
	Endpoint string
	P256dh   string
	Auth     string
}

// Subscribe stores a guest's push subscription. The device UUID must resolve to
// guestID within the session, so a caller can only register notifications for
// its own guest identity.
func (m *ManagePush) Subscribe(
	ctx context.Context, sessionID, guestID int64, deviceUUID string, in PushSubscriptionInput,
) error {
	deviceUUID = strings.TrimSpace(deviceUUID)
	in.Endpoint = strings.TrimSpace(in.Endpoint)
	in.P256dh = strings.TrimSpace(in.P256dh)
	in.Auth = strings.TrimSpace(in.Auth)
	if deviceUUID == "" || in.Endpoint == "" || in.P256dh == "" || in.Auth == "" {
		return domain.ErrValidation
	}

	guest, err := m.guests.Resolve(ctx, sessionID, deviceUUID)
	if err != nil {
		return err
	}
	if guest.ID != guestID {
		return domain.ErrPermissionDenied
	}

	_, err = m.subs.Upsert(ctx, domain.PushSubscription{
		GuestID:  guest.ID,
		Endpoint: in.Endpoint,
		P256dh:   in.P256dh,
		Auth:     in.Auth,
	})
	return err
}
