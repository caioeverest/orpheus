package push

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/domain"
)

type fakeSubs struct {
	mu      sync.Mutex
	byGuest map[int64][]domain.PushSubscription
	deleted []string
}

func (f *fakeSubs) Upsert(_ context.Context, sub domain.PushSubscription) (domain.PushSubscription, error) {
	return sub, nil
}

func (f *fakeSubs) ListByGuest(_ context.Context, guestID int64) ([]domain.PushSubscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.byGuest[guestID], nil
}

func (f *fakeSubs) DeleteByEndpoint(_ context.Context, endpoint string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, endpoint)
	return nil
}

func resp(status int) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(""))}
}

func newTestSender(subs domain.PushSubscriptionRepository, send sendFunc) *Sender {
	return &Sender{
		subs:       subs,
		log:        zap.NewNop(),
		send:       send,
		subscriber: "https://orpheus.test",
		vapidPub:   "pub",
		vapidKey:   "key",
	}
}

func TestDeliverSendsOnePerSubscriptionWithPayload(t *testing.T) {
	store := &fakeSubs{byGuest: map[int64][]domain.PushSubscription{
		7: {
			{GuestID: 7, Endpoint: "https://push/a", P256dh: "p1", Auth: "a1"},
			{GuestID: 7, Endpoint: "https://push/b", P256dh: "p2", Auth: "a2"},
		},
	}}

	var mu sync.Mutex
	var sent [][]byte
	send := func(_ context.Context, msg []byte, _ *webpush.Subscription, _ *webpush.Options) (*http.Response, error) {
		mu.Lock()
		sent = append(sent, msg)
		mu.Unlock()
		return resp(http.StatusCreated), nil
	}

	newTestSender(store, send).deliverUpNext(context.Background(), 7, "Bohemian Rhapsody", "Bob")

	if len(sent) != 2 {
		t.Fatalf("sent %d notifications, want one per subscription (2)", len(sent))
	}
	if !strings.Contains(string(sent[0]), "up next") ||
		!strings.Contains(string(sent[0]), "Bohemian Rhapsody") {
		t.Fatalf("payload missing title/song: %s", sent[0])
	}
	if len(store.deleted) != 0 {
		t.Fatalf("healthy endpoints must not be pruned: %v", store.deleted)
	}
}

func TestDeliverPrunesGoneSubscription(t *testing.T) {
	store := &fakeSubs{byGuest: map[int64][]domain.PushSubscription{
		7: {{GuestID: 7, Endpoint: "https://push/dead", P256dh: "p", Auth: "a"}},
	}}
	send := func(_ context.Context, _ []byte, _ *webpush.Subscription, _ *webpush.Options) (*http.Response, error) {
		return resp(http.StatusGone), nil
	}

	newTestSender(store, send).deliverUpNext(context.Background(), 7, "Song", "Singer")

	if len(store.deleted) != 1 || store.deleted[0] != "https://push/dead" {
		t.Fatalf("dead endpoint not pruned on 410: %v", store.deleted)
	}
}

func TestPushUpNextSkipsWhenVapidUnconfigured(t *testing.T) {
	store := &fakeSubs{}
	s := newTestSender(store, func(context.Context, []byte, *webpush.Subscription, *webpush.Options) (*http.Response, error) {
		t.Fatal("send must not run without VAPID keys")
		return nil, nil
	})
	s.vapidPub = ""
	s.vapidKey = ""
	s.PushUpNext(1, "t", "s") // must be a no-op, no goroutine send
}
