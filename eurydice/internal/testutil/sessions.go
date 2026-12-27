package testutil

import (
	"context"
	"sort"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

type Sessions struct {
	seq      int64
	sessions map[int64]domain.Session
	hostHash map[int64]string
	byToken  map[string]int64
	Username func(int64) string
}

func NewSessions() *Sessions {
	return &Sessions{
		sessions: map[int64]domain.Session{},
		hostHash: map[int64]string{},
		byToken:  map[string]int64{},
	}
}

func (s *Sessions) CreateWithTokens(
	_ context.Context, hostTokenHash, sessionToken, locale string, ownerID int64,
) (domain.Session, error) {
	s.seq++
	sess := domain.Session{ID: s.seq, StartedAt: time.Unix(s.seq, 0), Locale: locale, OwnerID: ownerID}
	s.sessions[sess.ID] = sess
	s.hostHash[sess.ID] = hostTokenHash
	s.byToken[sessionToken] = sess.ID
	return sess, nil
}

func (s *Sessions) GetBySessionToken(_ context.Context, token string) (domain.Session, error) {
	id, ok := s.byToken[token]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return s.sessions[id], nil
}

func (s *Sessions) HostTokenHash(_ context.Context, id int64) (string, error) {
	h, ok := s.hostHash[id]
	if !ok {
		return "", domain.ErrSessionNotFound
	}
	return h, nil
}

func (s *Sessions) End(_ context.Context, id int64) (domain.Session, error) {
	sess, ok := s.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	now := time.Unix(s.seq, 0)
	sess.EndedAt = &now
	s.sessions[id] = sess
	return sess, nil
}

func (s *Sessions) Get(_ context.Context, id int64) (domain.Session, error) {
	sess, ok := s.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return sess, nil
}

func (s *Sessions) ListSummaries(
	_ context.Context, _ *domain.SessionCursor, limit int, ownerID int64,
) (domain.SessionSummaryPage, error) {
	page := domain.SessionSummaryPage{}
	for _, sess := range s.sessions {
		if ownerID != 0 && sess.OwnerID != ownerID {
			continue
		}
		sum := domain.SessionSummary{Session: sess}
		if sess.OwnerID != 0 && s.Username != nil {
			sum.OwnerUsername = s.Username(sess.OwnerID)
		}
		page.Summaries = append(page.Summaries, sum)
	}
	sort.Slice(page.Summaries, func(i, j int) bool {
		return page.Summaries[i].ID > page.Summaries[j].ID
	})
	if limit > 0 && limit < len(page.Summaries) {
		page.Summaries = page.Summaries[:limit]
	}
	return page, nil
}
