package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

// --- fakes ------------------------------------------------------------------

type fakeNotifier struct {
	queue   int
	session int
}

func (f *fakeNotifier) QueueChanged(int64)   { f.queue++ }
func (f *fakeNotifier) SessionChanged(int64) { f.session++ }

type fakeSessionRepo struct {
	rows   map[int64]domain.Session
	nextID int64
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{rows: map[int64]domain.Session{}}
}

func (r *fakeSessionRepo) Create(context.Context) (domain.Session, error) {
	r.nextID++
	s := domain.Session{ID: r.nextID, StartedAt: time.Now()}
	r.rows[s.ID] = s
	return s, nil
}

func (r *fakeSessionRepo) End(_ context.Context, id int64) (domain.Session, error) {
	s, ok := r.rows[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	now := time.Now()
	s.EndedAt = &now
	r.rows[id] = s
	return s, nil
}

func (r *fakeSessionRepo) Get(_ context.Context, id int64) (domain.Session, error) {
	s, ok := r.rows[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s, nil
}

func (r *fakeSessionRepo) GetActive(context.Context) (domain.Session, error) {
	var best domain.Session
	found := false
	for _, s := range r.rows {
		if s.Active() && (!found || s.ID > best.ID) {
			best, found = s, true
		}
	}
	if !found {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return best, nil
}

func (r *fakeSessionRepo) List(context.Context) ([]domain.Session, error) {
	out := make([]domain.Session, 0, len(r.rows))
	for _, s := range r.rows {
		out = append(out, s)
	}
	return out, nil
}

func (r *fakeSessionRepo) Reactivate(_ context.Context, id int64) (domain.Session, error) {
	s, ok := r.rows[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	s.EndedAt = nil
	r.rows[id] = s
	return s, nil
}

type fakeQueueRepo struct {
	rows   map[int64]domain.QueueItem
	nextID int64
}

func newFakeQueueRepo() *fakeQueueRepo {
	return &fakeQueueRepo{rows: map[int64]domain.QueueItem{}}
}

func (r *fakeQueueRepo) Add(_ context.Context, item domain.QueueItem) (domain.QueueItem, error) {
	r.nextID++
	item.ID = r.nextID
	item.Position = len(r.rows)
	r.rows[item.ID] = item
	return item, nil
}

func (r *fakeQueueRepo) Get(_ context.Context, id int64) (domain.QueueItem, error) {
	it, ok := r.rows[id]
	if !ok {
		return domain.QueueItem{}, domain.ErrQueueItemNotFound
	}
	return it, nil
}

func (r *fakeQueueRepo) ListBySession(_ context.Context, sessionID int64) ([]domain.QueueItem, error) {
	out := make([]domain.QueueItem, 0)
	for _, it := range r.rows {
		if it.SessionID == sessionID {
			out = append(out, it)
		}
	}
	// sort by position
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1].Position > out[j].Position; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out, nil
}

func (r *fakeQueueRepo) Reorder(_ context.Context, _ int64, orderedIDs []int64) error {
	for pos, id := range orderedIDs {
		it, ok := r.rows[id]
		if !ok {
			return domain.ErrQueueItemNotFound
		}
		it.Position = pos
		r.rows[id] = it
	}
	return nil
}

func (r *fakeQueueRepo) Remove(_ context.Context, id int64) error {
	if _, ok := r.rows[id]; !ok {
		return domain.ErrQueueItemNotFound
	}
	delete(r.rows, id)
	return nil
}

func (r *fakeQueueRepo) SetStatus(_ context.Context, id int64, status domain.QueueStatus) error {
	it, ok := r.rows[id]
	if !ok {
		return domain.ErrQueueItemNotFound
	}
	it.Status = status
	if status == domain.StatusDone || status == domain.StatusSkipped {
		now := time.Now()
		it.SungAt = &now
	}
	r.rows[id] = it
	return nil
}

func (r *fakeQueueRepo) SetScore(_ context.Context, id int64, score int) error {
	it, ok := r.rows[id]
	if !ok {
		return domain.ErrQueueItemNotFound
	}
	it.Score = &score
	r.rows[id] = it
	return nil
}

func (r *fakeQueueRepo) UpdateSinger(_ context.Context, id int64, singer string) error {
	it, ok := r.rows[id]
	if !ok {
		return domain.ErrQueueItemNotFound
	}
	it.SingerName = singer
	r.rows[id] = it
	return nil
}

func (r *fakeQueueRepo) ResetForReplay(_ context.Context, sessionID int64) error {
	for id, it := range r.rows {
		if it.SessionID == sessionID {
			it.Status = domain.StatusQueued
			it.Score = nil
			it.SungAt = nil
			r.rows[id] = it
		}
	}
	return nil
}

type fakeSettingsRepo struct {
	row   domain.Settings
	saved bool
}

func (r *fakeSettingsRepo) Get(context.Context) (domain.Settings, error) {
	if !r.saved {
		return domain.DefaultSettings(), nil
	}
	return r.row, nil
}

func (r *fakeSettingsRepo) Save(_ context.Context, s domain.Settings) error {
	r.row, r.saved = s, true
	return nil
}

// --- tests ------------------------------------------------------------------

func TestManageSessionStartCreatesThenResumes(t *testing.T) {
	ctx := context.Background()
	repo := newFakeSessionRepo()
	n := &fakeNotifier{}
	q := newFakeQueueRepo()
	uc := NewManageSession(repo, q, NewGetLeaderboard(q), n)

	first, err := uc.Start(ctx)
	if err != nil {
		t.Fatalf("first Start: %v", err)
	}
	if n.session != 1 {
		t.Fatalf("expected 1 SessionChanged on create, got %d", n.session)
	}

	second, err := uc.Start(ctx)
	if err != nil {
		t.Fatalf("second Start: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("expected resume of session %d, got %d", first.ID, second.ID)
	}
	if n.session != 1 {
		t.Errorf("resume should not emit SessionChanged, got %d", n.session)
	}

	if _, err := uc.End(ctx, first.ID); err != nil {
		t.Fatalf("End: %v", err)
	}
	if n.session != 2 {
		t.Errorf("End should emit SessionChanged, total got %d", n.session)
	}

	third, err := uc.Start(ctx)
	if err != nil {
		t.Fatalf("third Start: %v", err)
	}
	if third.ID == first.ID {
		t.Errorf("after End a new session should be created, reused %d", first.ID)
	}
}

func TestManageQueueOperationsEmit(t *testing.T) {
	ctx := context.Background()
	repo := newFakeQueueRepo()
	n := &fakeNotifier{}
	uc := NewManageQueue(repo, n)

	a, err := uc.Add(ctx, 1, AddInput{VideoID: "v1", Title: "A", SingerName: "Ana"})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	b, _ := uc.Add(ctx, 1, AddInput{VideoID: "v2", Title: "B", SingerName: "Bob"})
	if n.queue != 2 {
		t.Fatalf("expected 2 QueueChanged after 2 adds, got %d", n.queue)
	}

	if err := uc.Reorder(ctx, 1, []int64{b.ID, a.ID}); err != nil {
		t.Fatalf("Reorder: %v", err)
	}
	list, _ := uc.List(ctx, 1)
	if len(list) != 2 || list[0].ID != b.ID {
		t.Fatalf("reorder not applied: %+v", list)
	}

	if err := uc.SetStatus(ctx, a.ID, domain.StatusDone); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	got, _ := repo.Get(ctx, a.ID)
	if got.Status != domain.StatusDone || got.SungAt == nil {
		t.Errorf("SetStatus(done) should stamp SungAt: %+v", got)
	}

	if err := uc.SetScore(ctx, a.ID, 88); err != nil {
		t.Fatalf("SetScore: %v", err)
	}
	got, _ = repo.Get(ctx, a.ID)
	if got.Score == nil || *got.Score != 88 {
		t.Errorf("SetScore not applied: %+v", got)
	}

	if err := uc.Remove(ctx, b.ID); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	list, _ = uc.List(ctx, 1)
	if len(list) != 1 {
		t.Errorf("expected 1 item after remove, got %d", len(list))
	}

	// 2 adds + 1 reorder + setstatus + setscore + remove = 6
	if n.queue != 6 {
		t.Errorf("expected 6 QueueChanged emissions, got %d", n.queue)
	}
}

func TestManageQueueMutateMissingItem(t *testing.T) {
	ctx := context.Background()
	uc := NewManageQueue(newFakeQueueRepo(), &fakeNotifier{})
	if err := uc.SetScore(ctx, 999, 50); err == nil {
		t.Error("expected error scoring a missing item")
	}
}

func TestGetLeaderboardAggregatesAndSorts(t *testing.T) {
	ctx := context.Background()
	repo := newFakeQueueRepo()
	score := func(v int) *int { return &v }

	// Ana: 80, 100 (avg 90); Bob: 95 (avg 95); Cid: unscored/queued -> excluded.
	repo.rows[1] = domain.QueueItem{ID: 1, SessionID: 7, SingerName: "Ana", Status: domain.StatusDone, Score: score(80)}
	repo.rows[2] = domain.QueueItem{ID: 2, SessionID: 7, SingerName: "Ana", Status: domain.StatusDone, Score: score(100)}
	repo.rows[3] = domain.QueueItem{ID: 3, SessionID: 7, SingerName: "Bob", Status: domain.StatusDone, Score: score(95)}
	repo.rows[4] = domain.QueueItem{ID: 4, SessionID: 7, SingerName: "Cid", Status: domain.StatusDone, Score: nil}
	repo.rows[5] = domain.QueueItem{ID: 5, SessionID: 7, SingerName: "Dot", Status: domain.StatusQueued, Score: score(99)}
	repo.rows[6] = domain.QueueItem{ID: 6, SessionID: 99, SingerName: "Eve", Status: domain.StatusDone, Score: score(100)}

	board, err := NewGetLeaderboard(repo).For(ctx, 7)
	if err != nil {
		t.Fatalf("For: %v", err)
	}
	if len(board) != 2 {
		t.Fatalf("expected 2 ranked singers, got %d: %+v", len(board), board)
	}
	if board[0].SingerName != "Bob" || board[0].AverageScore != 95 {
		t.Errorf("expected Bob first (avg 95), got %+v", board[0])
	}
	if board[1].SingerName != "Ana" || board[1].Songs != 2 || board[1].TotalScore != 180 || board[1].AverageScore != 90 {
		t.Errorf("unexpected Ana entry: %+v", board[1])
	}
}

func TestManageSettingsGetSaveValidates(t *testing.T) {
	ctx := context.Background()
	repo := &fakeSettingsRepo{}
	uc := NewManageSettings(repo)

	got, err := uc.Get(ctx)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != domain.DefaultSettings() {
		t.Errorf("first-run Get should be defaults, got %+v", got)
	}

	saved, err := uc.Save(ctx, domain.Settings{GapSeconds: 30, CountdownSeconds: 99, PreloadCount: -1, DisplayMode: "bogus"})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if saved.CountdownSeconds > saved.GapSeconds {
		t.Errorf("countdown should be clamped <= gap: %+v", saved)
	}
	if saved.PreloadCount < 0 {
		t.Errorf("preload should be clamped non-negative: %+v", saved)
	}
	if saved.DisplayMode != domain.DisplayModeAuto {
		t.Errorf("invalid display mode should fall back to auto: %+v", saved)
	}
}
