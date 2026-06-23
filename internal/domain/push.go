package domain

import (
	"context"
	"time"
)

// PushSubscription is a guest's Web Push endpoint (the browser's PushManager
// subscription) used to deliver the "you're up next" cue when their tab is
// backgrounded or their phone is locked.
type PushSubscription struct {
	ID        int64
	GuestID   int64
	Endpoint  string
	P256dh    string
	Auth      string
	CreatedAt time.Time
}

type PushSubscriptionRepository interface {
	// Upsert stores a guest's subscription, refreshing the keys when the same
	// (guest, endpoint) re-subscribes.
	Upsert(ctx context.Context, sub PushSubscription) (PushSubscription, error)
	ListByGuest(ctx context.Context, guestID int64) ([]PushSubscription, error)
	// DeleteByEndpoint prunes a dead endpoint (the push service answered
	// 404/410), removing it for every guest that registered it.
	DeleteByEndpoint(ctx context.Context, endpoint string) error
}

// UpNextPusher delivers the up-next Web Push to a guest. The realtime hub calls
// it on the now-playing transition; implementations must not block the hub
// fan-out (send asynchronously).
type UpNextPusher interface {
	PushUpNext(guestID int64, title, singerName string)
}
