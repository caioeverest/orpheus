package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

// SessionSummary is a past/active session with a quick performance snapshot.
type SessionSummary struct {
	ID        int64
	StartedAt time.Time
	EndedAt   *time.Time
	Active    bool
	Songs     int
	TopSinger string
	TopScore  int
}

type ManageSession struct {
	sessions    domain.SessionRepository
	queue       domain.QueueRepository
	leaderboard *GetLeaderboard
	notifier    domain.Notifier
}

func NewManageSession(
	sessions domain.SessionRepository,
	queue domain.QueueRepository,
	leaderboard *GetLeaderboard,
	notifier domain.Notifier,
) *ManageSession {
	return &ManageSession{
		sessions:    sessions,
		queue:       queue,
		leaderboard: leaderboard,
		notifier:    notifier,
	}
}

// List returns every session, most recent first, with a song count and the
// session's top singer/score.
func (m *ManageSession) List(ctx context.Context) ([]SessionSummary, error) {
	sessions, err := m.sessions.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SessionSummary, 0, len(sessions))
	for _, s := range sessions {
		items, err := m.queue.ListBySession(ctx, s.ID)
		if err != nil {
			return nil, err
		}
		sum := SessionSummary{
			ID:        s.ID,
			StartedAt: s.StartedAt,
			EndedAt:   s.EndedAt,
			Active:    s.Active(),
			Songs:     len(items),
		}
		if board, lbErr := m.leaderboard.For(ctx, s.ID); lbErr == nil && len(board) > 0 {
			sum.TopSinger = board[0].SingerName
			sum.TopScore = int(board[0].AverageScore)
		}
		out = append(out, sum)
	}
	return out, nil
}

// Restart reopens a session as the active one and requeues all its songs so it
// can be played again from scratch.
func (m *ManageSession) Restart(ctx context.Context, id int64) (domain.Session, error) {
	if active, err := m.sessions.GetActive(ctx); err == nil {
		if active.ID != id {
			if _, endErr := m.sessions.End(ctx, active.ID); endErr != nil {
				return domain.Session{}, endErr
			}
		}
	} else if !errors.Is(err, domain.ErrSessionNotFound) {
		return domain.Session{}, err
	}

	reopened, err := m.sessions.Reactivate(ctx, id)
	if err != nil {
		return domain.Session{}, err
	}
	if err := m.queue.ResetForReplay(ctx, id); err != nil {
		return domain.Session{}, err
	}
	m.notifier.SessionChanged(reopened.ID)
	m.notifier.QueueChanged(reopened.ID)
	return reopened, nil
}

// Start resumes the active session if one is open, otherwise creates a new one.
func (m *ManageSession) Start(ctx context.Context) (domain.Session, error) {
	active, err := m.sessions.GetActive(ctx)
	if err == nil {
		return active, nil
	}
	if !errors.Is(err, domain.ErrSessionNotFound) {
		return domain.Session{}, err
	}

	created, err := m.sessions.Create(ctx)
	if err != nil {
		return domain.Session{}, err
	}
	m.notifier.SessionChanged(created.ID)
	return created, nil
}

func (m *ManageSession) End(ctx context.Context, id int64) (domain.Session, error) {
	ended, err := m.sessions.End(ctx, id)
	if err != nil {
		return domain.Session{}, err
	}
	m.notifier.SessionChanged(ended.ID)
	return ended, nil
}

func (m *ManageSession) Get(ctx context.Context, id int64) (domain.Session, error) {
	return m.sessions.Get(ctx, id)
}

func (m *ManageSession) Active(ctx context.Context) (domain.Session, error) {
	return m.sessions.GetActive(ctx)
}
