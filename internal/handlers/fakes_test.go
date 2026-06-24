package handlers

import (
	"context"
	"sort"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

// fakeSessionStore is an in-memory CloudSessionRepository + SessionRepository +
// SessionSummaryRepository for handler tests that run without a database.
type fakeSessionStore struct {
	seq      int64
	sessions map[int64]domain.Session
	hostHash map[int64]string
	byToken  map[string]int64
}

func newFakeSessionStore() *fakeSessionStore {
	return &fakeSessionStore{
		sessions: map[int64]domain.Session{},
		hostHash: map[int64]string{},
		byToken:  map[string]int64{},
	}
}

func (s *fakeSessionStore) CreateWithTokens(
	_ context.Context, hostTokenHash, sessionToken, locale string,
) (domain.Session, error) {
	s.seq++
	sess := domain.Session{ID: s.seq, StartedAt: time.Now(), Locale: locale}
	s.sessions[sess.ID] = sess
	s.hostHash[sess.ID] = hostTokenHash
	s.byToken[sessionToken] = sess.ID
	return sess, nil
}

func (s *fakeSessionStore) GetBySessionToken(_ context.Context, token string) (domain.Session, error) {
	id, ok := s.byToken[token]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s.sessions[id], nil
}

func (s *fakeSessionStore) HostTokenHash(_ context.Context, id int64) (string, error) {
	h, ok := s.hostHash[id]
	if !ok {
		return "", domain.ErrSessionNotFound
	}
	return h, nil
}

func (s *fakeSessionStore) Create(_ context.Context) (domain.Session, error) {
	s.seq++
	sess := domain.Session{ID: s.seq, StartedAt: time.Now()}
	s.sessions[sess.ID] = sess
	return sess, nil
}

func (s *fakeSessionStore) End(_ context.Context, id int64) (domain.Session, error) {
	sess, ok := s.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	now := time.Now()
	sess.EndedAt = &now
	s.sessions[id] = sess
	return sess, nil
}

func (s *fakeSessionStore) Get(_ context.Context, id int64) (domain.Session, error) {
	sess, ok := s.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return sess, nil
}

func (s *fakeSessionStore) GetActive(_ context.Context) (domain.Session, error) {
	for _, sess := range s.sessions {
		if sess.Active() {
			return sess, nil
		}
	}
	return domain.Session{}, domain.ErrSessionNotFound
}

func (s *fakeSessionStore) List(_ context.Context) ([]domain.Session, error) {
	out := make([]domain.Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		out = append(out, sess)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (s *fakeSessionStore) Reactivate(_ context.Context, id int64) (domain.Session, error) {
	sess, ok := s.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	sess.EndedAt = nil
	s.sessions[id] = sess
	return sess, nil
}

func (s *fakeSessionStore) ListSummaries(
	_ context.Context, _ *domain.SessionCursor, limit int,
) (domain.SessionSummaryPage, error) {
	sessions, _ := s.List(context.Background())
	if limit <= 0 || limit > len(sessions) {
		limit = len(sessions)
	}
	page := domain.SessionSummaryPage{}
	for i := 0; i < limit; i++ {
		page.Summaries = append(page.Summaries, domain.SessionSummary{Session: sessions[i]})
	}
	return page, nil
}

type fakeQueueRepo struct {
	seq  int64
	rows map[int64]domain.QueueItem
}

func newFakeQueueRepo() *fakeQueueRepo {
	return &fakeQueueRepo{rows: map[int64]domain.QueueItem{}}
}

func (r *fakeQueueRepo) Add(_ context.Context, item domain.QueueItem) (domain.QueueItem, error) {
	r.seq++
	item.ID = r.seq
	item.Position = len(r.rows)
	if item.Status == "" {
		item.Status = domain.StatusQueued
	}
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
	sort.Slice(out, func(i, j int) bool {
		if out[i].Position != out[j].Position {
			return out[i].Position < out[j].Position
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (r *fakeQueueRepo) Reorder(_ context.Context, sessionID int64, orderedIDs []int64) error {
	for pos, id := range orderedIDs {
		if it, ok := r.rows[id]; ok && it.SessionID == sessionID {
			it.Position = pos
			r.rows[id] = it
		}
	}
	return nil
}

func (r *fakeQueueRepo) Remove(_ context.Context, id int64) error {
	delete(r.rows, id)
	return nil
}

func (r *fakeQueueRepo) SetStatus(_ context.Context, id int64, status domain.QueueStatus) error {
	it, ok := r.rows[id]
	if !ok {
		return domain.ErrQueueItemNotFound
	}
	it.Status = status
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
			r.rows[id] = it
		}
	}
	return nil
}

type fakeGuestRepo struct {
	seq  int64
	rows map[int64]domain.Guest
}

func newFakeGuestRepo() *fakeGuestRepo {
	return &fakeGuestRepo{rows: map[int64]domain.Guest{}}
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
	r.seq++
	g := domain.Guest{
		ID: r.seq, SessionID: sessionID, DeviceUUID: deviceUUID,
		Name: name, CreatedAt: time.Now(),
	}
	r.rows[g.ID] = g
	return g, nil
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

type fakePushRepo struct {
	seq  int64
	rows map[int64]domain.PushSubscription
}

func newFakePushRepo() *fakePushRepo {
	return &fakePushRepo{rows: map[int64]domain.PushSubscription{}}
}

func (r *fakePushRepo) Upsert(
	_ context.Context, sub domain.PushSubscription,
) (domain.PushSubscription, error) {
	for id, s := range r.rows {
		if s.GuestID == sub.GuestID && s.Endpoint == sub.Endpoint {
			s.P256dh = sub.P256dh
			s.Auth = sub.Auth
			r.rows[id] = s
			return s, nil
		}
	}
	r.seq++
	sub.ID = r.seq
	r.rows[sub.ID] = sub
	return sub, nil
}

func (r *fakePushRepo) ListByGuest(
	_ context.Context, guestID int64,
) ([]domain.PushSubscription, error) {
	var out []domain.PushSubscription
	for _, s := range r.rows {
		if s.GuestID == guestID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *fakePushRepo) DeleteByEndpoint(_ context.Context, endpoint string) error {
	for id, s := range r.rows {
		if s.Endpoint == endpoint {
			delete(r.rows, id)
		}
	}
	return nil
}

type fakeSearcher struct{}

func (fakeSearcher) Search(_ context.Context, _ string, _ int) ([]domain.VideoCandidate, error) {
	return []domain.VideoCandidate{{VideoID: "abc", Title: "Song karaoke", IsKaraoke: true}}, nil
}

type fakeMetadata struct{}

func (fakeMetadata) Lookup(
	_ context.Context, _, _ string, _ time.Duration,
) (domain.TrackMetadata, error) {
	return domain.TrackMetadata{}, nil
}
