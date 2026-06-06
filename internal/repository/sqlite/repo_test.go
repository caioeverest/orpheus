package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/caioeverest/orpheus/internal/domain"
)

func newTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := openAt(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("openAt: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestMigrationsApplyOnFreshDB(t *testing.T) {
	db := newTestDB(t)
	for _, tbl := range []string{"sessions", "queue_items", "settings", "schema_migrations"} {
		var name string
		err := db.QueryRow(
			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, tbl,
		).Scan(&name)
		if err != nil {
			t.Fatalf("table %q missing: %v", tbl, err)
		}
	}
}

func TestSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := NewSessionRepo(newTestDB(t))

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
}

// seedQueue creates a session with two queued songs (John, then Anna).
func seedQueue(t *testing.T, db *DB) (domain.Session, domain.QueueItem, domain.QueueItem) {
	t.Helper()
	ctx := context.Background()
	sess, err := NewSessionRepo(db).Create(ctx)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	queue := NewQueueRepo(db)
	a, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v1", Title: "Wicked Game", Artist: "Chris Isaak", SingerName: "John"})
	if err != nil {
		t.Fatalf("add a: %v", err)
	}
	b, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v2", Title: "Espelho", Artist: "Mari Froes", SingerName: "Anna"})
	if err != nil {
		t.Fatalf("add b: %v", err)
	}
	return sess, a, b
}

func TestQueueAddAssignsPositionAndDefaults(t *testing.T) {
	_, a, b := seedQueue(t, newTestDB(t))
	if a.Position != 0 || b.Position != 1 {
		t.Fatalf("positions = %d, %d; want 0, 1", a.Position, b.Position)
	}
	if a.Status != domain.StatusQueued {
		t.Fatalf("default status = %q, want queued", a.Status)
	}
	if a.SingerName != "John" {
		t.Fatalf("singer = %q, want John", a.SingerName)
	}
}

func TestQueueReorderAndRemove(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	queue := NewQueueRepo(db)
	sess, a, b := seedQueue(t, db)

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
}

func TestQueueSetScoreAndStatus(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	queue := NewQueueRepo(db)
	_, a, _ := seedQueue(t, db)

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
	if got.Status != domain.StatusDone {
		t.Fatalf("status = %q, want done", got.Status)
	}
	if got.SungAt == nil {
		t.Fatal("SungAt should be stamped on done")
	}
}

func TestQueueCascadeOnSessionDelete(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	sessions := NewSessionRepo(db)
	queue := NewQueueRepo(db)

	sess, _ := sessions.Create(ctx)
	if _, err := queue.Add(ctx, domain.QueueItem{SessionID: sess.ID, VideoID: "v1"}); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, sess.ID); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	items, err := queue.ListBySession(ctx, sess.ID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("cascade failed, items = %+v", items)
	}
}

func TestSettingsSeedDefaultsAndSave(t *testing.T) {
	ctx := context.Background()
	repo := NewSettingsRepo(newTestDB(t))

	s, err := repo.Get(ctx)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	def := domain.DefaultSettings()
	if s != def {
		t.Fatalf("seeded settings = %+v, want %+v", s, def)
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
