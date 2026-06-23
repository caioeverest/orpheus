// Package push delivers the "you're up next" Web Push notification to a guest's
// registered browser subscriptions. It is wired into the realtime hub as the
// domain.UpNextPusher and sends asynchronously so a slow or unreachable push
// service never stalls the SSE fan-out. Dead endpoints (404/410) are pruned.
package push

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/domain"
	"github.com/caioeverest/orpheus/internal/serverconfig"
)

const (
	deliverTimeout = 10 * time.Second
	// pushTTL keeps the cue briefly if the device is offline; the moment is
	// time-sensitive, so it should not linger long.
	pushTTL = 60
)

// sendFunc abstracts webpush.SendNotificationWithContext so the delivery and
// prune logic is unit-testable without a real push service.
type sendFunc func(ctx context.Context, message []byte, sub *webpush.Subscription, opts *webpush.Options) (*http.Response, error)

var _ domain.UpNextPusher = (*Sender)(nil)

type Sender struct {
	subs       domain.PushSubscriptionRepository
	log        *zap.Logger
	send       sendFunc
	subscriber string
	vapidPub   string
	vapidKey   string
}

func NewSender(
	cfg serverconfig.Config,
	subs domain.PushSubscriptionRepository,
	log *zap.Logger,
) *Sender {
	return &Sender{
		subs:       subs,
		log:        log,
		send:       webpush.SendNotificationWithContext,
		subscriber: cfg.PublicURL,
		vapidPub:   cfg.VAPIDPublic,
		vapidKey:   cfg.VAPIDKey,
	}
}

type payload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
}

func (s *Sender) PushUpNext(guestID int64, title, singerName string) {
	if s.vapidPub == "" || s.vapidKey == "" {
		s.log.Debug("skipping push: VAPID keys not configured", zap.Int64("guest_id", guestID))
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), deliverTimeout)
		defer cancel()
		s.deliverUpNext(ctx, guestID, title, singerName)
	}()
}

func (s *Sender) deliverUpNext(ctx context.Context, guestID int64, title, singerName string) {
	subs, err := s.subs.ListByGuest(ctx, guestID)
	if err != nil {
		s.log.Error("loading push subscriptions", zap.Int64("guest_id", guestID), zap.Error(err))
		return
	}
	if len(subs) == 0 {
		return
	}

	msg, err := json.Marshal(payload{
		Title: "You're up next 🎤",
		Body:  upNextBody(title, singerName),
		URL:   "/",
	})
	if err != nil {
		s.log.Error("encoding push payload", zap.Error(err))
		return
	}

	opts := &webpush.Options{
		Subscriber:      s.subscriber,
		VAPIDPublicKey:  s.vapidPub,
		VAPIDPrivateKey: s.vapidKey,
		TTL:             pushTTL,
		Urgency:         webpush.UrgencyHigh,
	}

	for _, sub := range subs {
		s.deliverOne(ctx, sub, msg, opts)
	}
}

func upNextBody(title, singerName string) string {
	switch {
	case title != "" && singerName != "":
		return singerName + ", get ready — " + title
	case title != "":
		return "Get ready — " + title
	case singerName != "":
		return singerName + ", you're on next"
	default:
		return "It's almost your turn 🎤"
	}
}

func (s *Sender) deliverOne(
	ctx context.Context, sub domain.PushSubscription, msg []byte, opts *webpush.Options,
) {
	resp, err := s.send(ctx, msg, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, opts)
	if err != nil {
		s.log.Warn("sending push", zap.Int64("guest_id", sub.GuestID), zap.Error(err))
		return
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		if derr := s.subs.DeleteByEndpoint(ctx, sub.Endpoint); derr != nil {
			s.log.Error("pruning dead subscription", zap.Error(derr))
		}
		return
	}
	if resp.StatusCode >= http.StatusBadRequest {
		s.log.Warn("push service rejected notification",
			zap.Int64("guest_id", sub.GuestID), zap.Int("status", resp.StatusCode))
	}
}
