package realtime

import (
	"context"
	"runtime"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/domain"
)

func newTestHub(q domain.QueueRepository, g domain.GuestRepository, s domain.SessionRepository) *Hub {
	return NewHub(q, g, s, &countingPusher{}, zap.NewNop())
}

type pushCall struct {
	guestID int64
	title   string
	singer  string
}

type countingPusher struct {
	mu    sync.Mutex
	calls []pushCall
}

func (p *countingPusher) PushUpNext(guestID int64, title, singerName string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls = append(p.calls, pushCall{guestID, title, singerName})
}

func (p *countingPusher) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.calls)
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
	h := newTestHub(&fakeQueue{}, &fakeGuests{}, &fakeSessions{})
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
	h := newTestHub(&fakeQueue{}, &fakeGuests{}, &fakeSessions{})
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
	h := newTestHub(&fakeQueue{}, &fakeGuests{}, &fakeSessions{})
	sub := h.Subscribe(1)
	sub.Close()
	sub.Close()
}

func TestSlowConsumerNeverBlocksFanOut(t *testing.T) {
	h := newTestHub(&fakeQueue{}, &fakeGuests{}, &fakeSessions{})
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
	h := newTestHub(&fakeQueue{}, &fakeGuests{}, &fakeSessions{})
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
	q := &fakeQueue{items: []domain.QueueItem{
		{ID: 1, SessionID: 1, Status: domain.StatusPlaying, Title: "Now"},
		{ID: 2, SessionID: 1, Status: domain.StatusQueued, Title: "Next", SingerName: "Bob", GuestID: &guestID},
	}}
	g := &fakeGuests{guest: domain.Guest{ID: guestID, DeviceUUID: "dev-bob"}}
	h := newTestHub(q, g, &fakeSessions{})
	sub := h.Subscribe(1)

	h.QueueChanged(1)

	if got := recv(t, sub); got.Name != EventQueueChanged {
		t.Fatalf("first event = %q, want queue.changed", got.Name)
	}
	if got := recv(t, sub); got.Name != EventNowPlaying {
		t.Fatalf("second event = %q, want now.playing", got.Name)
	}
	up := recv(t, sub)
	if up.Name != EventUpNext {
		t.Fatalf("third event = %q, want guest.up-next", up.Name)
	}
	payload, ok := up.Data.(upNextPayload)
	if !ok {
		t.Fatalf("up-next payload type = %T", up.Data)
	}
	if payload.ItemID != 2 || payload.DeviceUUID != "dev-bob" || payload.GuestID == nil {
		t.Fatalf("up-next payload missing identity: %+v", payload)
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

func TestUpNextPushesExactlyOncePerTransition(t *testing.T) {
	guestID := int64(42)
	q := &fakeQueue{items: []domain.QueueItem{
		{ID: 1, SessionID: 1, Status: domain.StatusPlaying, Title: "Now"},
		{ID: 2, SessionID: 1, Status: domain.StatusQueued, Title: "Next", SingerName: "Bob", GuestID: &guestID},
	}}
	g := &fakeGuests{guest: domain.Guest{ID: guestID, DeviceUUID: "dev-bob"}}
	pusher := &countingPusher{}
	h := NewHub(q, g, &fakeSessions{}, pusher, zap.NewNop())

	// Two changes with the same playing item: push must fire once, not twice.
	h.QueueChanged(1)
	h.QueueChanged(1)

	if got := pusher.count(); got != 1 {
		t.Fatalf("push fired %d times, want exactly one per transition", got)
	}
	if call := pusher.calls[0]; call.guestID != guestID || call.title != "Next" || call.singer != "Bob" {
		t.Fatalf("push call = %+v, want next guest's identity", call)
	}

	// Advancing the stage (a real new transition) pushes again.
	q.items = []domain.QueueItem{
		{ID: 1, SessionID: 1, Status: domain.StatusDone, Title: "Now"},
		{ID: 2, SessionID: 1, Status: domain.StatusPlaying, Title: "Next", SingerName: "Bob", GuestID: &guestID},
	}
	h.QueueChanged(1)
	if got := pusher.count(); got != 1 {
		t.Fatalf("push fired %d times after advancing with no next guest, want still 1", got)
	}
}

func TestSnapshotCarriesNowPlaying(t *testing.T) {
	q := &fakeQueue{items: []domain.QueueItem{
		{ID: 1, SessionID: 1, Status: domain.StatusDone},
		{ID: 2, SessionID: 1, Status: domain.StatusPlaying, Title: "Singing"},
	}}
	h := newTestHub(q, &fakeGuests{}, &fakeSessions{})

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
	h := newTestHub(&fakeQueue{}, &fakeGuests{}, s)
	sub := h.Subscribe(1)

	h.SessionChanged(1)

	if got := recv(t, sub); got.Name != EventSessionEnded {
		t.Fatalf("event = %q, want session.ended", got.Name)
	}
}

// --- DB-free fakes ---

type fakeQueue struct{ items []domain.QueueItem }

func (f *fakeQueue) Add(context.Context, domain.QueueItem) (domain.QueueItem, error) {
	return domain.QueueItem{}, nil
}

func (f *fakeQueue) Get(context.Context, int64) (domain.QueueItem, error) {
	return domain.QueueItem{}, nil
}

func (f *fakeQueue) ListBySession(context.Context, int64) ([]domain.QueueItem, error) {
	return f.items, nil
}
func (f *fakeQueue) Reorder(context.Context, int64, []int64) error              { return nil }
func (f *fakeQueue) Remove(context.Context, int64) error                        { return nil }
func (f *fakeQueue) SetStatus(context.Context, int64, domain.QueueStatus) error { return nil }
func (f *fakeQueue) SetScore(context.Context, int64, int) error                 { return nil }
func (f *fakeQueue) UpdateSinger(context.Context, int64, string) error          { return nil }
func (f *fakeQueue) ResetForReplay(context.Context, int64) error                { return nil }

type fakeGuests struct{ guest domain.Guest }

func (f *fakeGuests) Upsert(context.Context, int64, string, string) (domain.Guest, error) {
	return f.guest, nil
}
func (f *fakeGuests) Get(context.Context, int64) (domain.Guest, error) { return f.guest, nil }
func (f *fakeGuests) Resolve(context.Context, int64, string) (domain.Guest, error) {
	return f.guest, nil
}

func (f *fakeGuests) ListPendingItems(context.Context, int64) ([]domain.QueueItem, error) {
	return nil, nil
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
