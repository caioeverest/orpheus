package usecase

import (
	"context"
	"fmt"

	"github.com/caioeverest/orpheus/eurydice/auth"
	"github.com/caioeverest/orpheus/internal/domain"
)

// SessionCredentials are the raw tokens returned once at session creation; only
// the host token hash is persisted, the session token is stored as-is.
type SessionCredentials struct {
	Session      domain.Session
	HostToken    string
	SessionToken string
}

type CloudSession struct {
	repo      domain.CloudSessionRepository
	sessions  domain.SessionRepository
	summaries domain.SessionSummaryRepository
	notifier  domain.Notifier
}

func NewCloudSession(
	repo domain.CloudSessionRepository,
	sessions domain.SessionRepository,
	summaries domain.SessionSummaryRepository,
	notifier domain.Notifier,
) *CloudSession {
	return &CloudSession{repo: repo, sessions: sessions, summaries: summaries, notifier: notifier}
}

func (c *CloudSession) Create(ctx context.Context, locale string, ownerID int64) (SessionCredentials, error) {
	hostToken, err := auth.NewToken()
	if err != nil {
		return SessionCredentials{}, err
	}
	sessionToken, err := auth.NewToken()
	if err != nil {
		return SessionCredentials{}, err
	}

	sess, err := c.repo.CreateWithTokens(ctx, auth.Hash(hostToken), sessionToken, normalizeLocale(locale), ownerID)
	if err != nil {
		return SessionCredentials{}, fmt.Errorf("creating session: %w", err)
	}
	c.notifier.SessionChanged(sess.ID)

	return SessionCredentials{Session: sess, HostToken: hostToken, SessionToken: sessionToken}, nil
}

func (c *CloudSession) Get(ctx context.Context, id int64) (domain.Session, error) {
	return c.sessions.Get(ctx, id)
}

func normalizeLocale(locale string) string {
	if locale == "pt-BR" {
		return locale
	}
	return "en"
}

func (c *CloudSession) End(ctx context.Context, id int64) (domain.Session, error) {
	ended, err := c.sessions.End(ctx, id)
	if err != nil {
		return domain.Session{}, err
	}
	c.notifier.SessionChanged(ended.ID)
	return ended, nil
}

func (c *CloudSession) ListSummaries(
	ctx context.Context, after *domain.SessionCursor, limit int, ownerID int64,
) (domain.SessionSummaryPage, error) {
	return c.summaries.ListSummaries(ctx, after, limit, ownerID)
}
