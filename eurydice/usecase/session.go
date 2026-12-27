package usecase

import (
	"context"
	"fmt"

	"github.com/caioeverest/orpheus/eurydice/auth"
	"github.com/caioeverest/orpheus/internal/domain"
)

// SessionCredentials includes the host token, which is returned only at creation.
type SessionCredentials struct {
	Session      domain.Session
	HostToken    string
	SessionToken string
}

type ManageSession struct {
	repo     domain.SessionRepository
	notifier domain.Notifier
}

func NewManageSession(repo domain.SessionRepository, notifier domain.Notifier) *ManageSession {
	return &ManageSession{repo: repo, notifier: notifier}
}

func (m *ManageSession) Create(ctx context.Context, locale string, ownerID int64) (SessionCredentials, error) {
	hostToken, err := auth.NewToken()
	if err != nil {
		return SessionCredentials{}, err
	}
	sessionToken, err := auth.NewToken()
	if err != nil {
		return SessionCredentials{}, err
	}

	sess, err := m.repo.CreateWithTokens(ctx, auth.Hash(hostToken), sessionToken, normalizeLocale(locale), ownerID)
	if err != nil {
		return SessionCredentials{}, fmt.Errorf("creating session: %w", err)
	}
	m.notifier.SessionChanged(sess.ID)

	return SessionCredentials{Session: sess, HostToken: hostToken, SessionToken: sessionToken}, nil
}

func (m *ManageSession) Get(ctx context.Context, id int64) (domain.Session, error) {
	return m.repo.Get(ctx, id)
}

func normalizeLocale(locale string) string {
	if locale == "pt-BR" {
		return locale
	}
	return "en"
}

func (m *ManageSession) End(ctx context.Context, id int64) (domain.Session, error) {
	ended, err := m.repo.End(ctx, id)
	if err != nil {
		return domain.Session{}, err
	}
	m.notifier.SessionChanged(ended.ID)
	return ended, nil
}

func (m *ManageSession) ListSummaries(
	ctx context.Context, after *domain.SessionCursor, limit int, ownerID int64,
) (domain.SessionSummaryPage, error) {
	return m.repo.ListSummaries(ctx, after, limit, ownerID)
}
