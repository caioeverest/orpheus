package realtime

import (
	"context"
	"runtime"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/eurydice/internal/testutil"
	"github.com/caioeverest/orpheus/internal/domain"
)

func newTestHub(q domain.QueueRepository, s domain.SessionRepository) *Hub {
	return NewHub(q, s, zap.NewNop())
}

func recv(t *testing.T, sub *Subscription) Event {
	t.Helper()
	select {
	case ev, ok := <-sub.Events():
		if !ok {
			t.Fatal("subscription channel closed unexpectedly")
		}
		return ev
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
		return Event{}
	}
}

func TestPublishFanOutReachesEverySubscriber(t *testing.T) {
	h := newTestHub(testutil.NewQueue(), &fakeSessions{})
	subs := []*Subscription{h.Subscribe(1), h.Subscribe(1), h.Subscribe(1)}
	other := h.Subscribe(2)

	h.publish(1, Event{Name: EventQueueChanged})

	for i, sub := range subs {
		if got := recv(t, sub); got.Name != EventQueueChanged {
			t.Fatalf("subscriber %d got %q, want %q", i, got.Name, EventQueueChanged)
		}
	}
	select {
	case ev := <-other.Events():
		t.Fatalf("subscriber on another session received %q", ev.Name)
	default:
	}
}

func TestUnsubscribeStopsDeliveryAndCleansTopic(t *testing.T) {
	h := newTestHub(testutil.NewQueue(), &fakeSessions{})
	sub := h.Subscribe(7)
	sub.Close()

	if _, ok := <-sub.Events(); ok {
		t.Fatal("channel should be closed after unsubscribe")
	}

	h.mu.Lock()
	_, present := h.topics[7]
	h.mu.Unlock()
	if present {
		t.Fatal("topic should be removed once its last subscriber leaves")
	}

	// Publishing to a session with no subscribers must not panic.
	h.publish(7, Event{Name: EventQueueChanged})
}

func TestDoubleCloseIsSafe(_ *testing.T) {
	h := newTestHub(testutil.NewQueue(), &fakeSessions{})
	sub := h.Subscribe(1)
	sub.Close()
	sub.Close()
}

func TestSlowConsumerNeverBlocksFanOut(t *testing.T) {
	h := newTestHub(testutil.NewQueue(), &fakeSessions{})
	slow := h.Subscribe(1)
	fast := h.Subscribe(1)

	done := make(chan struct{})
	go func() {
		for range subscriberBuffer + 10 {
			h.publish(1, Event{Name: EventQueueChanged})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("publish blocked on a slow consumer")
	}

	_ = slow
	if got := recv(t, fast); got.Name != EventQueueChanged {
		t.Fatalf("fast consumer should still receive, got %q", got.Name)
	}
}

func TestSubscribeCloseLeavesNoGoroutines(t *testing.T) {
	h := newTestHub(testutil.NewQueue(), &fakeSessions{})
	before := runtime.NumGoroutine()
	for range 50 {
		sub := h.Subscribe(1)
		sub.Close()
	}
	runtime.GC()
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Fatalf("goroutine leak: before %d, after %d", before, after)
	}
}

func TestQueueChangedEmitsTransitionOnce(t *testing.T) {
	guestID := int64(42)
	q := &testutil.Queue{Rows: map[int64]domain.QueueItem{
		1: {ID: 1, SessionID: 1, Status: domain.StatusPlaying, Title: "Now"},
		2: {ID: 2, SessionID: 1, Status: domain.StatusQueued, Title: "Next", SingerName: "Bob", GuestID: &guestID},
	}}
	h := newTestHub(q, &fakeSessions{})
	sub := h.Subscribe(1)

	h.QueueChanged(1)

	if got := recv(t, sub); got.Name != EventQueueChanged {
		t.Fatalf("first event = %q, want queue.changed", got.Name)
	}
	if got := recv(t, sub); got.Name != EventNowPlaying {
		t.Fatalf("second event = %q, want now.playing", got.Name)
	}

	// A second change with the same playing item must not re-emit now.playing.
	h.QueueChanged(1)
	if got := recv(t, sub); got.Name != EventQueueChanged {
		t.Fatalf("second round event = %q, want only queue.changed", got.Name)
	}
	select {
	case ev := <-sub.Events():
		t.Fatalf("unexpected extra event on stable playing item: %q", ev.Name)
	default:
	}
}

func TestSnapshotCarriesNowPlaying(t *testing.T) {
	q := &testutil.Queue{Rows: map[int64]domain.QueueItem{
		1: {ID: 1, SessionID: 1, Status: domain.StatusDone},
		2: {ID: 2, SessionID: 1, Status: domain.StatusPlaying, Title: "Singing"},
	}}
	h := newTestHub(q, &fakeSessions{})

	ev, err := h.Snapshot(context.Background(), 1)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	snap, ok := ev.Data.(snapshotPayload)
	if !ok {
		t.Fatalf("snapshot payload type = %T", ev.Data)
	}
	if len(snap.Items) != 2 {
		t.Fatalf("snapshot items = %d, want 2", len(snap.Items))
	}
	if snap.NowPlaying == nil || snap.NowPlaying.ID != 2 {
		t.Fatalf("snapshot now-playing = %+v, want item 2", snap.NowPlaying)
	}
}

func TestSessionChangedEmitsEndedWhenInactive(t *testing.T) {
	ended := time.Now()
	s := &fakeSessions{session: domain.Session{ID: 1, EndedAt: &ended}}
	h := newTestHub(testutil.NewQueue(), s)
	sub := h.Subscribe(1)

	h.SessionChanged(1)

	if got := recv(t, sub); got.Name != EventSessionEnded {
		t.Fatalf("event = %q, want session.ended", got.Name)
	}
}

type fakeSessions struct{ session domain.Session }

func (f *fakeSessions) Create(context.Context) (domain.Session, error) { return f.session, nil }
func (f *fakeSessions) End(context.Context, int64) (domain.Session, error) {
	return f.session, nil
}
func (f *fakeSessions) Get(context.Context, int64) (domain.Session, error) { return f.session, nil }
func (f *fakeSessions) GetActive(context.Context) (domain.Session, error)  { return f.session, nil }
func (f *fakeSessions) List(context.Context) ([]domain.Session, error)     { return nil, nil }
func (f *fakeSessions) Reactivate(context.Context, int64) (domain.Session, error) {
	return f.session, nil
}
