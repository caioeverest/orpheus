package usecase

import (
	"context"
	"sort"
	"strings"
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

func (r *fakeQueueRepo) ClaimUnattributed(
	_ context.Context, sessionID, guestID int64, singerName string,
) (int64, error) {
	var claimed int64
	for id, it := range r.rows {
		if it.SessionID != sessionID || it.GuestID != nil {
			continue
		}
		if !strings.EqualFold(it.SingerName, singerName) {
			continue
		}
		it.GuestID = &guestID
		r.rows[id] = it
		claimed++
	}
	return claimed, nil
}

// fakeGuestRepo is an in-memory GuestRepository for leaderboard and claim tests.
type fakeGuestRepo struct {
	rows map[int64]domain.Guest
}

func newFakeGuestRepo() *fakeGuestRepo {
	return &fakeGuestRepo{rows: map[int64]domain.Guest{}}
}

func (r *fakeGuestRepo) seed(id, sessionID int64, name string) domain.Guest {
	g := domain.Guest{ID: id, SessionID: sessionID, DeviceUUID: "dev-" + name, Name: name}
	r.rows[id] = g
	return g
}

func (r *fakeGuestRepo) Upsert(
	_ context.Context, sessionID int64, deviceUUID, name string,
) (domain.Guest, error) {
	for id, g := range r.rows {
		if g.SessionID == sessionID && g.DeviceUUID == deviceUUID {
			g.Name = name
			r.rows[id] = g
			return g, nil
		}
	}
	id := int64(len(r.rows) + 1)
	return r.seed(id, sessionID, name), nil
}

func (r *fakeGuestRepo) Get(_ context.Context, id int64) (domain.Guest, error) {
	g, ok := r.rows[id]
	if !ok {
		return domain.Guest{}, domain.ErrGuestNotFound
	}
	return g, nil
}

func (r *fakeGuestRepo) Resolve(
	_ context.Context, sessionID int64, deviceUUID string,
) (domain.Guest, error) {
	for _, g := range r.rows {
		if g.SessionID == sessionID && g.DeviceUUID == deviceUUID {
			return g, nil
		}
	}
	return domain.Guest{}, domain.ErrGuestNotFound
}

func (r *fakeGuestRepo) ListPendingItems(_ context.Context, _ int64) ([]domain.QueueItem, error) {
	return nil, nil
}

func (r *fakeGuestRepo) ListBySession(_ context.Context, sessionID int64) ([]domain.Guest, error) {
	out := make([]domain.Guest, 0)
	for _, g := range r.rows {
		if g.SessionID == sessionID {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// --- tests ------------------------------------------------------------------

func TestManageSessionStartCreatesThenResumes(t *testing.T) {
	ctx := context.Background()
	repo := newFakeSessionRepo()
	n := &fakeNotifier{}
	q := newFakeQueueRepo()
	uc := NewManageSession(repo, q, NewGetLeaderboard(q, newFakeGuestRepo()), n)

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

	board, err := NewGetLeaderboard(repo, newFakeGuestRepo()).For(ctx, 7)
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

func TestGetLeaderboardCreditsEverySinger(t *testing.T) {
	ctx := context.Background()
	repo := newFakeQueueRepo()
	guests := newFakeGuestRepo()
	guests.seed(1, 7, "Amanda")
	guests.seed(2, 7, "Caio")
	guests.seed(3, 7, "Duda")
	score := func(v int) *int { return &v }
	amanda, caio := int64(1), int64(2)

	// A trio scored 90: every singer keeps the full 90. An unclaimed host
	// item scored 50 stays on a text row.
	repo.rows[1] = domain.QueueItem{
		ID: 1, SessionID: 7, GuestID: &amanda, CompanionGuestIDs: []int64{caio, 3},
		SingerName: "Amanda & Caio & Duda", Status: domain.StatusDone, Score: score(90),
	}
	repo.rows[2] = domain.QueueItem{
		ID: 2, SessionID: 7, SingerName: "Zeca", Status: domain.StatusDone, Score: score(50),
	}

	board, err := NewGetLeaderboard(repo, guests).For(ctx, 7)
	if err != nil {
		t.Fatalf("For: %v", err)
	}
	if len(board) != 4 {
		t.Fatalf("expected 4 ranked singers, got %d: %+v", len(board), board)
	}
	byName := map[string]LeaderboardEntry{}
	for _, e := range board {
		byName[e.SingerName] = e
	}
	for _, name := range []string{"Amanda", "Caio", "Duda"} {
		e, ok := byName[name]
		if !ok {
			t.Fatalf("missing %s in %+v", name, board)
		}
		if e.Songs != 1 || e.TotalScore != 90 || e.AverageScore != 90 {
			t.Errorf("%s should keep the full score, got %+v", name, e)
		}
	}
	if e := byName["Zeca"]; e.TotalScore != 50 {
		t.Errorf("unclaimed singer should keep a text row, got %+v", e)
	}
}

func TestManageGuestJoinClaimsUnattributedItems(t *testing.T) {
	ctx := context.Background()
	guests := newFakeGuestRepo()
	notifier := &fakeNotifier{}
	queue := newFakeQueueRepo()
	queue.rows[1] = domain.QueueItem{ID: 1, SessionID: 7, SingerName: "Bruno"}
	queue.rows[2] = domain.QueueItem{ID: 2, SessionID: 7, SingerName: "Outro"}
	uc := NewManageGuest(guests, queue, notifier)

	guest, err := uc.Join(ctx, 7, "device-b", " bruno ")
	if err != nil {
		t.Fatalf("Join: %v", err)
	}
	claimed, _ := queue.Get(ctx, 1)
	if claimed.GuestID == nil || *claimed.GuestID != guest.ID {
		t.Errorf("expected item 1 claimed by %d, got %+v", guest.ID, claimed.GuestID)
	}
	untouched, _ := queue.Get(ctx, 2)
	if untouched.GuestID != nil {
		t.Errorf("unrelated item must stay unattributed, got %+v", untouched.GuestID)
	}
	if notifier.queue != 1 {
		t.Errorf("expected one QueueChanged after a claim, got %d", notifier.queue)
	}
}

func TestManageGuestJoinWithoutClaimStaysQuiet(t *testing.T) {
	ctx := context.Background()
	notifier := &fakeNotifier{}
	uc := NewManageGuest(newFakeGuestRepo(), newFakeQueueRepo(), notifier)

	if _, err := uc.Join(ctx, 7, "device-a", "Ana"); err != nil {
		t.Fatalf("Join: %v", err)
	}
	if notifier.queue != 0 {
		t.Errorf("a claim-less join must not emit QueueChanged, got %d", notifier.queue)
	}
}
