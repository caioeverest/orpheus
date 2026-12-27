package usecase

import (
	"context"
	"errors"
	"sort"
	"testing"

	"github.com/caioeverest/orpheus/eurydice/internal/testutil"
	"github.com/caioeverest/orpheus/internal/domain"
)

type fakeNotifier struct {
	queue   int
	session int
}

func (f *fakeNotifier) QueueChanged(int64)   { f.queue++ }
func (f *fakeNotifier) SessionChanged(int64) { f.session++ }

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

func TestSessionNotifications(t *testing.T) {
	n := &fakeNotifier{}
	sessions := NewManageSession(testutil.NewSessions(), n)
	created, err := sessions.Create(t.Context(), "pt-BR", 1)
	if err != nil || !created.Session.Active() || n.session != 1 {
		t.Fatalf("create: %v, notifications = %d", err, n.session)
	}
	ended, err := sessions.End(t.Context(), created.Session.ID)
	if err != nil || ended.Active() || n.session != 2 {
		t.Fatalf("end: %v, notifications = %d", err, n.session)
	}
}

func TestManageQueueOperationsEmit(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewQueue()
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

	if err := uc.UpdatePlayback(ctx, 1, a.ID, domain.StatusPlaying, nil); err != nil {
		t.Fatal(err)
	}
	if got := repo.Rows[a.ID]; got.Status != domain.StatusPlaying || got.SungAt != nil {
		t.Errorf("playing item: %+v", got)
	}

	if err := uc.UpdatePlayback(ctx, 1, a.ID, domain.StatusDone, new(88)); err != nil {
		t.Fatal(err)
	}
	if got := repo.Rows[a.ID]; got.Status != domain.StatusDone || got.SungAt == nil || got.Score == nil || *got.Score != 88 {
		t.Errorf("scored item: %+v", got)
	}

	if err := uc.RemoveAs(ctx, 1, b.ID, Actor{IsHost: true}); err != nil {
		t.Fatal(err)
	}
	list, _ = uc.List(ctx, 1)
	if len(list) != 1 {
		t.Errorf("expected 1 item after remove, got %d", len(list))
	}

	if n.queue != 6 {
		t.Errorf("expected 6 QueueChanged emissions, got %d", n.queue)
	}
}

func TestMissingItemDoesNotNotify(t *testing.T) {
	n := &fakeNotifier{}
	uc := NewManageQueue(testutil.NewQueue(), n)
	err := uc.UpdatePlayback(t.Context(), 1, 999, domain.StatusDone, new(50))
	if !errors.Is(err, domain.ErrQueueItemNotFound) || n.queue != 0 {
		t.Fatalf("missing item: err = %v, notifications = %d", err, n.queue)
	}
}

func TestGetLeaderboardAggregatesAndSorts(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewQueue()

	// Ana: 80, 100 (avg 90); Bob: 95 (avg 95); Cid: unscored/queued -> excluded.
	repo.Rows[1] = domain.QueueItem{ID: 1, SessionID: 7, SingerName: "Ana", Status: domain.StatusDone, Score: new(80)}
	repo.Rows[2] = domain.QueueItem{ID: 2, SessionID: 7, SingerName: "Ana", Status: domain.StatusDone, Score: new(100)}
	repo.Rows[3] = domain.QueueItem{ID: 3, SessionID: 7, SingerName: "Bob", Status: domain.StatusDone, Score: new(95)}
	repo.Rows[4] = domain.QueueItem{ID: 4, SessionID: 7, SingerName: "Cid", Status: domain.StatusDone, Score: nil}
	repo.Rows[5] = domain.QueueItem{ID: 5, SessionID: 7, SingerName: "Dot", Status: domain.StatusQueued, Score: new(99)}
	repo.Rows[6] = domain.QueueItem{ID: 6, SessionID: 99, SingerName: "Eve", Status: domain.StatusDone, Score: new(100)}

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
	repo := testutil.NewQueue()
	guests := newFakeGuestRepo()
	guests.seed(1, 7, "Amanda")
	guests.seed(2, 7, "Caio")
	guests.seed(3, 7, "Duda")
	amanda, caio := int64(1), int64(2)

	// A trio scored 90: every singer keeps the full 90. An unclaimed host
	// item scored 50 stays on a text row.
	repo.Rows[1] = domain.QueueItem{
		ID: 1, SessionID: 7, GuestID: &amanda, CompanionGuestIDs: []int64{caio, 3},
		SingerName: "Amanda & Caio & Duda", Status: domain.StatusDone, Score: new(90),
	}
	repo.Rows[2] = domain.QueueItem{
		ID: 2, SessionID: 7, SingerName: "Zeca", Status: domain.StatusDone, Score: new(50),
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
	queue := testutil.NewQueue()
	queue.Rows[1] = domain.QueueItem{ID: 1, SessionID: 7, SingerName: "Bruno"}
	queue.Rows[2] = domain.QueueItem{ID: 2, SessionID: 7, SingerName: "Outro"}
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
	uc := NewManageGuest(newFakeGuestRepo(), testutil.NewQueue(), notifier)

	if _, err := uc.Join(ctx, 7, "device-a", "Ana"); err != nil {
		t.Fatalf("Join: %v", err)
	}
	if notifier.queue != 0 {
		t.Errorf("a claim-less join must not emit QueueChanged, got %d", notifier.queue)
	}
}
