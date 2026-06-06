// Package app is the Wails v3 delivery adapter. It exposes use cases to the
// frontend as a bound service and translates domain events into Wails events.
// It holds no business logic.
package app

import (
	"context"
	"sync"

	"github.com/caioeverest/orpheus/internal/buildinfo"
	"github.com/caioeverest/orpheus/internal/domain"
	"github.com/caioeverest/orpheus/internal/embed"
	"github.com/caioeverest/orpheus/internal/usecase"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct {
	build       buildinfo.Info
	search      *usecase.SearchSongs
	session     *usecase.ManageSession
	queue       *usecase.ManageQueue
	leaderboard *usecase.GetLeaderboard
	settings    *usecase.ManageSettings
	icons       IconAssets
	embed       *embed.Server

	muWin   sync.Mutex
	playWin *application.WebviewWindow
}

func NewApp(
	build buildinfo.Info,
	search *usecase.SearchSongs,
	session *usecase.ManageSession,
	queue *usecase.ManageQueue,
	leaderboard *usecase.GetLeaderboard,
	settings *usecase.ManageSettings,
	icons IconAssets,
	embedSrv *embed.Server,
) *App {
	return &App{
		build:       build,
		search:      search,
		session:     session,
		queue:       queue,
		leaderboard: leaderboard,
		settings:    settings,
		icons:       icons,
		embed:       embedSrv,
	}
}

// EmbedBaseURL is the loopback origin that serves the YouTube embed page.
func (a *App) EmbedBaseURL() string { return a.embed.BaseURL() }

func (a *App) OSTTracks() []string { return a.embed.Tracks() }

func (a *App) Version() buildinfo.Info { return a.build }

func (a *App) Ping() string { return "pong" }

func (a *App) Search(query string, limit int) ([]usecase.SearchResult, error) {
	return a.search.Search(context.Background(), query, limit)
}

func (a *App) StartSession() (domain.Session, error) {
	return a.session.Start(context.Background())
}

func (a *App) EndSession(id int64) (domain.Session, error) {
	return a.session.End(context.Background(), id)
}

func (a *App) ActiveSession() (domain.Session, error) {
	return a.session.Active(context.Background())
}

func (a *App) ListSessions() ([]usecase.SessionSummary, error) {
	return a.session.List(context.Background())
}

func (a *App) RestartSession(id int64) (domain.Session, error) {
	return a.session.Restart(context.Background(), id)
}

func (a *App) QueueList(sessionID int64) ([]domain.QueueItem, error) {
	return a.queue.List(context.Background(), sessionID)
}

func (a *App) AddToQueue(sessionID int64, in usecase.AddInput) (domain.QueueItem, error) {
	return a.queue.Add(context.Background(), sessionID, in)
}

func (a *App) ReorderQueue(sessionID int64, orderedIDs []int64) error {
	return a.queue.Reorder(context.Background(), sessionID, orderedIDs)
}

func (a *App) RemoveFromQueue(id int64) error {
	return a.queue.Remove(context.Background(), id)
}

func (a *App) SetQueueStatus(id int64, status string) error {
	return a.queue.SetStatus(context.Background(), id, domain.QueueStatus(status))
}

func (a *App) SetScore(id int64, score int) error {
	return a.queue.SetScore(context.Background(), id, score)
}

func (a *App) Leaderboard(sessionID int64) ([]usecase.LeaderboardEntry, error) {
	return a.leaderboard.For(context.Background(), sessionID)
}

func (a *App) GetSettings() (domain.Settings, error) {
	return a.settings.Get(context.Background())
}

func (a *App) SaveSettings(s domain.Settings) (domain.Settings, error) {
	saved, err := a.settings.Save(context.Background(), s)
	if err != nil {
		return domain.Settings{}, err
	}
	a.applyIcon(saved.IconChoice)
	return saved, nil
}
