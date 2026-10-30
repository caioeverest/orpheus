package handlers

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/caioeverest/orpheus/eurydice/auth"
	"github.com/caioeverest/orpheus/internal/domain"
)

// fakeSessionStore is an in-memory CloudSessionRepository + SessionRepository +
// SessionSummaryRepository for handler tests that run without a database.
type fakeSessionStore struct {
	seq      int64
	sessions map[int64]domain.Session
	hostHash map[int64]string
	byToken  map[string]int64
	// username resolves an owner id for the summary's owner column.
	username func(int64) string
}

func newFakeSessionStore() *fakeSessionStore {
	return &fakeSessionStore{
		sessions: map[int64]domain.Session{},
		hostHash: map[int64]string{},
		byToken:  map[string]int64{},
	}
}

func (s *fakeSessionStore) CreateWithTokens(
	_ context.Context, hostTokenHash, sessionToken, locale string, ownerID int64,
) (domain.Session, error) {
	s.seq++
	sess := domain.Session{ID: s.seq, StartedAt: time.Now(), Locale: locale, OwnerID: ownerID}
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
	_ context.Context, _ *domain.SessionCursor, limit int, ownerID int64,
) (domain.SessionSummaryPage, error) {
	sessions, _ := s.List(context.Background())
	page := domain.SessionSummaryPage{}
	for _, sess := range sessions {
		if ownerID != 0 && sess.OwnerID != ownerID {
			continue
		}
		sum := domain.SessionSummary{Session: sess}
		if sess.OwnerID != 0 && s.username != nil {
			sum.OwnerUsername = s.username(sess.OwnerID)
		}
		page.Summaries = append(page.Summaries, sum)
	}
	if limit > 0 && limit < len(page.Summaries) {
		page.Summaries = page.Summaries[:limit]
	}
	return page, nil
}

// fakeUserStore backs both user and token repository fakes; the two wrapper
// types keep each port's natural Create signature.
type fakeUserStore struct {
	seq    int64
	users  map[int64]domain.User
	tokens map[string]domain.AuthToken
}

func newFakeUserStore() *fakeUserStore {
	return &fakeUserStore{users: map[int64]domain.User{}, tokens: map[string]domain.AuthToken{}}
}

func (s *fakeUserStore) usersRepo() *fakeUserRepo   { return &fakeUserRepo{s} }
func (s *fakeUserStore) tokensRepo() *fakeTokenRepo { return &fakeTokenRepo{s} }

// seed inserts a user directly with a real bcrypt hash of password.
func (s *fakeUserStore) seed(t *testing.T, username, password string, role domain.Role, mustChange bool) domain.User {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	u, err := s.usersRepo().Create(context.Background(), domain.User{
		Username:           username,
		PasswordHash:       hash,
		Role:               role,
		MustChangePassword: mustChange,
	})
	if err != nil {
		t.Fatalf("seed user %s: %v", username, err)
	}
	return u
}

type fakeUserRepo struct{ *fakeUserStore }

func (r *fakeUserRepo) Create(_ context.Context, u domain.User) (domain.User, error) {
	for _, existing := range r.users {
		if existing.Username == u.Username {
			return domain.User{}, domain.ErrUsernameTaken
		}
	}
	r.seq++
	u.ID = r.seq
	u.CreatedAt = time.Now()
	u.UpdatedAt = u.CreatedAt
	r.users[u.ID] = u
	return u, nil
}

func (r *fakeUserRepo) CreateFirst(_ context.Context, u domain.User) (domain.User, error) {
	if len(r.users) > 0 {
		return domain.User{}, domain.ErrInvalidState
	}
	return r.Create(context.Background(), u)
}

func (r *fakeUserRepo) Get(_ context.Context, id int64) (domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *fakeUserRepo) GetByUsername(_ context.Context, username string) (domain.User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *fakeUserRepo) List(_ context.Context) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Username < out[j].Username })
	return out, nil
}

func (r *fakeUserRepo) Count(_ context.Context) (int64, error) {
	return int64(len(r.users)), nil
}

func (r *fakeUserRepo) UpdatePassword(_ context.Context, id int64, hash string, mustChange bool) error {
	u, ok := r.users[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.PasswordHash = hash
	u.MustChangePassword = mustChange
	r.users[id] = u
	return nil
}

func (r *fakeUserRepo) UpdateRole(_ context.Context, id int64, role domain.Role) error {
	u, ok := r.users[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.Role = role
	r.users[id] = u
	return nil
}

func (r *fakeUserRepo) UpdateMustChangePassword(_ context.Context, id int64, mustChange bool) error {
	u, ok := r.users[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.MustChangePassword = mustChange
	r.users[id] = u
	return nil
}

// fakeStatsRepo returns fixed aggregates for the dashboard endpoint tests.
type fakeStatsRepo struct {
	stats domain.SystemStats
}

func (r fakeStatsRepo) Stats(context.Context) (domain.SystemStats, error) {
	return r.stats, nil
}

type fakeTokenRepo struct{ *fakeUserStore }

func (r *fakeTokenRepo) Create(_ context.Context, tokenHash string, userID int64, expiresAt time.Time) error {
	r.tokens[tokenHash] = domain.AuthToken{TokenHash: tokenHash, UserID: userID, ExpiresAt: expiresAt}
	return nil
}

func (r *fakeTokenRepo) GetValid(_ context.Context, tokenHash string) (domain.AuthToken, error) {
	tok, ok := r.tokens[tokenHash]
	if !ok || !tok.ExpiresAt.After(time.Now()) {
		return domain.AuthToken{}, domain.ErrUserNotFound
	}
	return tok, nil
}

func (r *fakeTokenRepo) Delete(_ context.Context, tokenHash string) error {
	delete(r.tokens, tokenHash)
	return nil
}

func (r *fakeTokenRepo) DeleteExpired(_ context.Context) error {
	for hash, tok := range r.tokens {
		if !tok.ExpiresAt.After(time.Now()) {
			delete(r.tokens, hash)
		}
	}
	return nil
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
