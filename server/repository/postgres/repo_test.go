package postgres

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strconv"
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
		`TRUNCATE queue_items, guests, sessions, auth_tokens, users RESTART IDENTITY CASCADE`); err != nil {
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

	s, err := repo.CreateWithTokens(ctx, "host-hash", "session-token", "pt-BR", 0)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !s.Active() {
		t.Fatal("new session should be active")
	}

	active, err := repo.GetBySessionToken(ctx, "session-token")
	if err != nil || active.ID != s.ID || active.Locale != "pt-BR" {
		t.Fatalf("lookup by token = %+v, %v", active, err)
	}
	if hash, hashErr := repo.HostTokenHash(ctx, s.ID); hashErr != nil || hash != "host-hash" {
		t.Fatalf("host hash = %q, %v", hash, hashErr)
	}

	ended, err := repo.End(ctx, s.ID)
	if err != nil {
		t.Fatalf("end: %v", err)
	}
	if ended.Active() {
		t.Fatal("ended session should not be active")
	}
	if got, err := repo.Get(ctx, s.ID); err != nil || got.Active() {
		t.Fatalf("session after end = %+v, %v", got, err)
	}
	if _, err := repo.Get(ctx, 9999); !errors.Is(err, domain.ErrSessionNotFound) {
		t.Fatalf("Get missing = %v, want ErrSessionNotFound", err)
	}
}

func seedQueue(t *testing.T, pool *pgxpool.Pool) (domain.Session, domain.QueueItem, domain.QueueItem) {
	t.Helper()
	ctx := context.Background()
	sess, err := NewSessionRepo(pool).CreateWithTokens(ctx, "hash", "token", "en", 0)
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

func TestQueuePlayback(t *testing.T) {
	ctx := t.Context()
	pool := newTestPool(t)
	queue := NewQueueRepo(pool)
	sess, a, _ := seedQueue(t, pool)
	for _, step := range []struct {
		status   domain.QueueStatus
		score    *int
		finished bool
	}{
		{domain.StatusPlaying, nil, false},
		{domain.StatusSkipped, nil, true},
		{domain.StatusDone, new(87), true},
	} {
		if err := queue.UpdatePlayback(ctx, sess.ID, a.ID, step.status, step.score); err != nil {
			t.Fatal(err)
		}
		got, err := queue.Get(ctx, a.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != step.status || (got.SungAt != nil) != step.finished || !reflect.DeepEqual(got.Score, step.score) {
			t.Fatalf("after %s: %+v", step.status, got)
		}
	}
}

func TestPlaybackRejectsOtherSession(t *testing.T) {
	ctx := t.Context()
	pool := newTestPool(t)
	queue := NewQueueRepo(pool)
	sess, a, _ := seedQueue(t, pool)
	if err := queue.UpdatePlayback(ctx, sess.ID+1, a.ID, domain.StatusDone, new(42)); !errors.Is(err, domain.ErrQueueItemNotFound) {
		t.Fatalf("wrong session: %v", err)
	}
	if got, err := queue.Get(ctx, a.ID); err != nil || got.Status != domain.StatusQueued || got.Score != nil || got.SungAt != nil {
		t.Fatalf("queue item changed: %+v, err = %v", got, err)
	}
}

func TestQueueSharesSongBetweenGuests(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	sessions := NewSessionRepo(pool)
	guests := NewGuestRepo(pool)
	queue := NewQueueRepo(pool)

	sess, err := sessions.CreateWithTokens(ctx, "hash", "token", "en", 0)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	amanda, err := guests.Upsert(ctx, sess.ID, "device-a", "Amanda")
	if err != nil {
		t.Fatalf("upsert amanda: %v", err)
	}
	leo, err := guests.Upsert(ctx, sess.ID, "device-b", "Leo")
	if err != nil {
		t.Fatalf("upsert leo: %v", err)
	}

	shared, err := queue.Add(ctx, domain.QueueItem{
		SessionID:         sess.ID,
		GuestID:           &amanda.ID,
		CompanionGuestIDs: []int64{leo.ID},
		VideoID:           "v1",
		SingerName:        domain.JoinSingers([]string{"Amanda", "Leo"}),
	})
	if err != nil {
		t.Fatalf("add shared: %v", err)
	}
	got, err := queue.Get(ctx, shared.ID)
	if err != nil {
		t.Fatalf("get shared: %v", err)
	}
	if got.GuestID == nil || *got.GuestID != amanda.ID {
		t.Fatalf("guestId = %v, want %d", got.GuestID, amanda.ID)
	}
	if len(got.CompanionGuestIDs) != 1 || got.CompanionGuestIDs[0] != leo.ID {
		t.Fatalf("companionGuestIds = %v, want [%d]", got.CompanionGuestIDs, leo.ID)
	}

	solo, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v2", SingerName: "Nina"})
	if err != nil {
		t.Fatalf("add solo: %v", err)
	}
	got, _ = queue.Get(ctx, solo.ID)
	if len(got.CompanionGuestIDs) != 0 {
		t.Fatalf("solo companions = %v, want none", got.CompanionGuestIDs)
	}
}

func TestQueueClaimUnattributedItems(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	sessions := NewSessionRepo(pool)
	guests := NewGuestRepo(pool)
	queue := NewQueueRepo(pool)

	sess, err := sessions.CreateWithTokens(ctx, "hash", "token", "en", 0)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	leo, err := guests.Upsert(ctx, sess.ID, "device-b", "Leo")
	if err != nil {
		t.Fatalf("upsert leo: %v", err)
	}

	claimed, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v3", SingerName: "Bruno"})
	if err != nil {
		t.Fatalf("add claimed: %v", err)
	}
	other, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v4", SingerName: "Outro"})
	if err != nil {
		t.Fatalf("add other: %v", err)
	}

	n, err := queue.ClaimUnattributed(ctx, sess.ID, leo.ID, "bruno")
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if n != 1 {
		t.Fatalf("claimed %d rows, want 1", n)
	}
	got, _ := queue.Get(ctx, claimed.ID)
	if got.GuestID == nil || *got.GuestID != leo.ID {
		t.Fatalf("claimed guestId = %v, want %d", got.GuestID, leo.ID)
	}
	got, _ = queue.Get(ctx, other.ID)
	if got.GuestID != nil {
		t.Fatalf("unrelated item claimed by %v", got.GuestID)
	}
	// Already-owned rows are never re-claimed.
	if n, err = queue.ClaimUnattributed(ctx, sess.ID, leo.ID, "Bruno"); err != nil || n != 0 {
		t.Fatalf("second claim = %d, %v; want 0, nil", n, err)
	}
}

func TestGuestUpsertAndSessionLookup(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	sessions := NewSessionRepo(pool)
	guests := NewGuestRepo(pool)

	sess, err := sessions.CreateWithTokens(ctx, "hash", "token", "en", 0)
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

	if got, err := guests.Get(ctx, sess.ID, g.ID); err != nil || got.Name != again.Name {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if _, err := guests.Get(ctx, sess.ID+1, g.ID); !errors.Is(err, domain.ErrGuestNotFound) {
		t.Fatalf("Get outside session = %v, want ErrGuestNotFound", err)
	}
	if _, err := guests.Get(ctx, sess.ID, 9999); !errors.Is(err, domain.ErrGuestNotFound) {
		t.Fatalf("Get missing = %v, want ErrGuestNotFound", err)
	}
}

func TestGuestListBySession(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	sessions := NewSessionRepo(pool)
	guests := NewGuestRepo(pool)

	sess, err := sessions.CreateWithTokens(ctx, "hash", "token", "en", 0)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	other, err := sessions.CreateWithTokens(ctx, "other-hash", "other-token", "en", 0)
	if err != nil {
		t.Fatalf("create other session: %v", err)
	}

	if _, err = guests.Upsert(ctx, sess.ID, "device-1", "Ana"); err != nil {
		t.Fatalf("upsert first: %v", err)
	}
	if _, err = guests.Upsert(ctx, sess.ID, "device-2", "Bob"); err != nil {
		t.Fatalf("upsert second: %v", err)
	}
	if _, err = guests.Upsert(ctx, sess.ID, "device-1", "Ana Maria"); err != nil {
		t.Fatalf("rename first: %v", err)
	}
	if _, err = guests.Upsert(ctx, other.ID, "device-3", "Cleo"); err != nil {
		t.Fatalf("upsert other session: %v", err)
	}

	list, err := guests.ListBySession(ctx, sess.ID)
	if err != nil {
		t.Fatalf("list by session: %v", err)
	}
	if len(list) != 2 || list[0].Name != "Ana Maria" || list[1].Name != "Bob" {
		t.Fatalf("guests = %+v, want [Ana Maria, Bob]", list)
	}
}

// seedPlayedSession creates one admin-owned session with a single scored,
// finished song and one guest.
func seedPlayedSession(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	owner, err := NewUserRepo(pool).Create(ctx, domain.User{
		Username: "owner", PasswordHash: "x", Role: domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	sess, err := NewSessionRepo(pool).CreateWithTokens(ctx, "host-hash", "session-token", "en", owner.ID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	queue := NewQueueRepo(pool)
	item, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v1", SingerName: "Ana"})
	if err != nil {
		t.Fatalf("add item: %v", err)
	}
	if err := queue.UpdatePlayback(ctx, sess.ID, item.ID, domain.StatusDone, new(90)); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGuestRepo(pool).Upsert(ctx, sess.ID, "device-1", "Ana"); err != nil {
		t.Fatalf("guest: %v", err)
	}
}

func TestSystemStatsAggregates(t *testing.T) {
	pool := newTestPool(t)
	seedPlayedSession(t, pool)

	got, err := NewStatsRepo(pool).Stats(context.Background())
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	want := domain.SystemStats{
		Users: 1, Admins: 1,
		Sessions: 1, ActiveSessions: 1,
		Guests: 1, Songs: 1, SongsDone: 1,
		SessionsLast7d: 1, SongsDoneLast7d: 1,
		AverageScore: 90, ScoredSongs: 1,
	}
	if len(got.Daily) != 30 || got.Daily[29].Songs != 1 || got.Daily[29].Sessions != 1 || got.Daily[0].Date >= got.Daily[29].Date {
		t.Fatalf("daily activity = %+v", got.Daily)
	}
	got.Daily = nil
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
}

func TestDailyActivityExcludesSkippedSongs(t *testing.T) {
	pool := newTestPool(t)
	seedPlayedSession(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE queue_items SET status = 'skipped'`); err != nil {
		t.Fatal(err)
	}
	got, err := NewStatsRepo(pool).Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.SongsDoneLast7d != 0 || got.ScoredSongs != 0 || got.Daily[29].Songs != 0 {
		t.Fatalf("skipped song counted: %+v", got)
	}
}

func TestSystemStatsOnEmptyDatabase(t *testing.T) {
	pool := newTestPool(t)

	got, err := NewStatsRepo(pool).Stats(context.Background())
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if len(got.Daily) != 30 {
		t.Fatalf("daily buckets = %d", len(got.Daily))
	}
	for _, day := range got.Daily {
		if day.Date == "" || day.Sessions != 0 || day.Songs != 0 {
			t.Fatalf("unexpected activity: %+v", day)
		}
	}
	got.Daily = nil
	if !reflect.DeepEqual(got, domain.SystemStats{}) {
		t.Fatalf("empty database stats = %+v, want zeroes", got)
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
		s, err := sessions.CreateWithTokens(ctx, "hash", "token-"+strconv.Itoa(i), "en", 0)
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

	first, err := sessions.ListSummaries(ctx, nil, 2, 0)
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
		page, err = sessions.ListSummaries(ctx, page.Next, 2, 0)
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
