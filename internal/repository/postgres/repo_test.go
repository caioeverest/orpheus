package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caioeverest/orpheus/internal/domain"
	"github.com/caioeverest/orpheus/migrations"
)

// newTestPool returns a migrated, empty pool, or skips when no Postgres is
// reachable so the suite stays green on machines without a database.
func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres repository tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("connect Postgres: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("ping Postgres: %v", err)
	}
	if _, err := migrations.Up(ctx, pool); err != nil {
		pool.Close()
		t.Fatalf("migrate up: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`TRUNCATE push_subscriptions, queue_items, guests, sessions RESTART IDENTITY CASCADE`); err != nil {
		pool.Close()
		t.Fatalf("truncate: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	repo := NewSessionRepo(pool)

	s, err := repo.Create(ctx)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !s.Active() {
		t.Fatal("new session should be active")
	}

	active, err := repo.GetActive(ctx)
	if err != nil || active.ID != s.ID {
		t.Fatalf("GetActive = %+v, %v", active, err)
	}

	ended, err := repo.End(ctx, s.ID)
	if err != nil {
		t.Fatalf("end: %v", err)
	}
	if ended.Active() {
		t.Fatal("ended session should not be active")
	}
	if _, err := repo.GetActive(ctx); !errors.Is(err, domain.ErrSessionNotFound) {
		t.Fatalf("GetActive after end = %v, want ErrSessionNotFound", err)
	}
	if _, err := repo.Get(ctx, 9999); !errors.Is(err, domain.ErrSessionNotFound) {
		t.Fatalf("Get missing = %v, want ErrSessionNotFound", err)
	}

	reborn, err := repo.Reactivate(ctx, s.ID)
	if err != nil {
		t.Fatalf("reactivate: %v", err)
	}
	if !reborn.Active() {
		t.Fatal("reactivated session should be active")
	}
}

// seedQueue creates a session with two queued songs (John, then Anna).
func seedQueue(t *testing.T, pool *pgxpool.Pool) (domain.Session, domain.QueueItem, domain.QueueItem) {
	t.Helper()
	ctx := context.Background()
	sess, err := NewSessionRepo(pool).Create(ctx)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	queue := NewQueueRepo(pool)
	a, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v1", SingerName: "John"})
	if err != nil {
		t.Fatalf("add a: %v", err)
	}
	b, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v2", SingerName: "Anna"})
	if err != nil {
		t.Fatalf("add b: %v", err)
	}
	return sess, a, b
}

func TestQueueAddReorderAndRemove(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	queue := NewQueueRepo(pool)
	sess, a, b := seedQueue(t, pool)

	if a.Position != 0 || b.Position != 1 {
		t.Fatalf("positions = %d, %d; want 0, 1", a.Position, b.Position)
	}
	if a.Status != domain.StatusQueued {
		t.Fatalf("default status = %q, want queued", a.Status)
	}

	if err := queue.Reorder(ctx, sess.ID, []int64{b.ID, a.ID}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	items, err := queue.ListBySession(ctx, sess.ID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 || items[0].ID != b.ID || items[1].ID != a.ID {
		t.Fatalf("order after reorder = %+v", items)
	}

	if err := queue.Remove(ctx, b.ID); err != nil {
		t.Fatalf("remove: %v", err)
	}
	items, _ = queue.ListBySession(ctx, sess.ID)
	if len(items) != 1 || items[0].ID != a.ID {
		t.Fatalf("after remove = %+v", items)
	}

	if _, err := queue.Get(ctx, 9999); !errors.Is(err, domain.ErrQueueItemNotFound) {
		t.Fatalf("Get missing = %v, want ErrQueueItemNotFound", err)
	}
}

func TestQueueScoreStatusAndReset(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	queue := NewQueueRepo(pool)
	sess, a, _ := seedQueue(t, pool)

	if err := queue.SetScore(ctx, a.ID, 87); err != nil {
		t.Fatalf("set score: %v", err)
	}
	if err := queue.SetStatus(ctx, a.ID, domain.StatusDone); err != nil {
		t.Fatalf("set status: %v", err)
	}
	got, err := queue.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get a: %v", err)
	}
	if got.Score == nil || *got.Score != 87 {
		t.Fatalf("score = %v, want 87", got.Score)
	}
	if got.Status != domain.StatusDone || got.SungAt == nil {
		t.Fatalf("status/sungAt = %q/%v", got.Status, got.SungAt)
	}

	if err := queue.ResetForReplay(ctx, sess.ID); err != nil {
		t.Fatalf("reset: %v", err)
	}
	got, _ = queue.Get(ctx, a.ID)
	if got.Status != domain.StatusQueued || got.Score != nil || got.SungAt != nil {
		t.Fatalf("after reset = %+v", got)
	}
}

func TestGuestUpsertAndPendingItems(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	sessions := NewSessionRepo(pool)
	guests := NewGuestRepo(pool)
	queue := NewQueueRepo(pool)

	sess, err := sessions.Create(ctx)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	g, err := guests.Upsert(ctx, sess.ID, "device-1", "Mari")
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	again, err := guests.Upsert(ctx, sess.ID, "device-1", "Mariana")
	if err != nil {
		t.Fatalf("upsert rename: %v", err)
	}
	if again.ID != g.ID {
		t.Fatalf("upsert created a second guest: %d != %d", again.ID, g.ID)
	}
	if again.Name != "Mariana" {
		t.Fatalf("name = %q, want Mariana", again.Name)
	}

	pending, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, GuestID: &g.ID, VideoID: "v1"})
	if err != nil {
		t.Fatalf("add pending: %v", err)
	}
	sung, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, GuestID: &g.ID, VideoID: "v2"})
	if err != nil {
		t.Fatalf("add sung: %v", err)
	}
	if err := queue.SetStatus(ctx, sung.ID, domain.StatusDone); err != nil {
		t.Fatalf("set done: %v", err)
	}

	items, err := guests.ListPendingItems(ctx, g.ID)
	if err != nil {
		t.Fatalf("list pending: %v", err)
	}
	if len(items) != 1 || items[0].ID != pending.ID {
		t.Fatalf("pending = %+v, want only %d", items, pending.ID)
	}
	if items[0].GuestID == nil || *items[0].GuestID != g.ID {
		t.Fatalf("guest id not round-tripped: %+v", items[0].GuestID)
	}

	if _, err := guests.Get(ctx, 9999); !errors.Is(err, domain.ErrGuestNotFound) {
		t.Fatalf("Get missing = %v, want ErrGuestNotFound", err)
	}
}

func TestPushSubscriptionUpsertListAndPrune(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	sessions := NewSessionRepo(pool)
	guests := NewGuestRepo(pool)
	push := NewPushRepo(pool)

	sess, err := sessions.Create(ctx)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	g, err := guests.Upsert(ctx, sess.ID, "device-1", "Mari")
	if err != nil {
		t.Fatalf("upsert guest: %v", err)
	}

	first, err := push.Upsert(ctx, domain.PushSubscription{
		GuestID: g.ID, Endpoint: "https://push.example/abc", P256dh: "p1", Auth: "a1",
	})
	if err != nil {
		t.Fatalf("upsert sub: %v", err)
	}

	// Re-subscribing the same endpoint refreshes keys in place (no duplicate).
	again, err := push.Upsert(ctx, domain.PushSubscription{
		GuestID: g.ID, Endpoint: "https://push.example/abc", P256dh: "p2", Auth: "a2",
	})
	if err != nil {
		t.Fatalf("re-upsert sub: %v", err)
	}
	if again.ID != first.ID || again.P256dh != "p2" || again.Auth != "a2" {
		t.Fatalf("upsert did not refresh in place: %+v", again)
	}

	subs, err := push.ListByGuest(ctx, g.ID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(subs) != 1 || subs[0].Endpoint != "https://push.example/abc" {
		t.Fatalf("subs = %+v, want one endpoint", subs)
	}

	if err := push.DeleteByEndpoint(ctx, "https://push.example/abc"); err != nil {
		t.Fatalf("prune: %v", err)
	}
	subs, _ = push.ListByGuest(ctx, g.ID)
	if len(subs) != 0 {
		t.Fatalf("after prune = %+v, want empty", subs)
	}
}

func TestSettingsSeedDefaultsAndSave(t *testing.T) {
	ctx := context.Background()
	repo := NewSettingsRepo(newTestPool(t))

	s, err := repo.Get(ctx)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if s != domain.DefaultSettings() {
		t.Fatalf("seeded settings = %+v, want defaults", s)
	}

	s.GapSeconds = 30
	s.DisplayMode = domain.DisplayModeDual
	if err := repo.Save(ctx, s); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := repo.Get(ctx)
	if err != nil {
		t.Fatalf("get 2: %v", err)
	}
	if got.GapSeconds != 30 || got.DisplayMode != domain.DisplayModeDual {
		t.Fatalf("persisted = %+v", got)
	}
}

func TestListSummariesCursorPagination(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	sessions := NewSessionRepo(pool)
	guests := NewGuestRepo(pool)
	queue := NewQueueRepo(pool)

	var created []int64
	for i := 0; i < 5; i++ {
		s, err := sessions.Create(ctx)
		if err != nil {
			t.Fatalf("create session %d: %v", i, err)
		}
		created = append(created, s.ID)
		if _, err := queue.Add(ctx, domain.QueueItem{SessionID: s.ID, VideoID: "v"}); err != nil {
			t.Fatalf("seed queue: %v", err)
		}
		if _, err := guests.Upsert(ctx, s.ID, "dev", "Guest"); err != nil {
			t.Fatalf("seed guest: %v", err)
		}
	}

	first, err := sessions.ListSummaries(ctx, nil, 2)
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if len(first.Summaries) != 2 || first.Next == nil {
		t.Fatalf("page 1 = %d items, next=%v", len(first.Summaries), first.Next)
	}
	if first.Summaries[0].SongCount != 1 || first.Summaries[0].GuestCount != 1 {
		t.Fatalf("counts = %+v", first.Summaries[0])
	}

	var seen []int64
	page := first
	for {
		for _, s := range page.Summaries {
			seen = append(seen, s.ID)
		}
		if page.Next == nil {
			break
		}
		page, err = sessions.ListSummaries(ctx, page.Next, 2)
		if err != nil {
			t.Fatalf("next page: %v", err)
		}
	}
	if len(seen) != len(created) {
		t.Fatalf("paged through %d sessions, want %d", len(seen), len(created))
	}
	// newest-first: the last created id should appear first.
	if seen[0] != created[len(created)-1] {
		t.Fatalf("first summary id = %d, want newest %d", seen[0], created[len(created)-1])
	}
}
