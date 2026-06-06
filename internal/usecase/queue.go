package usecase

import (
	"context"

	"github.com/caioeverest/orpheus/internal/domain"
)

type AddInput struct {
	VideoID    string
	Title      string
	Artist     string
	ArtworkURL string
	SingerName string
}

type ManageQueue struct {
	queue    domain.QueueRepository
	notifier domain.Notifier
}

func NewManageQueue(queue domain.QueueRepository, notifier domain.Notifier) *ManageQueue {
	return &ManageQueue{queue: queue, notifier: notifier}
}

func (m *ManageQueue) Add(ctx context.Context, sessionID int64, in AddInput) (domain.QueueItem, error) {
	item, err := m.queue.Add(ctx, domain.QueueItem{
		SessionID:  sessionID,
		VideoID:    in.VideoID,
		Title:      in.Title,
		Artist:     in.Artist,
		ArtworkURL: in.ArtworkURL,
		SingerName: in.SingerName,
		Status:     domain.StatusQueued,
	})
	if err != nil {
		return domain.QueueItem{}, err
	}
	m.notifier.QueueChanged(sessionID)
	return item, nil
}

func (m *ManageQueue) List(ctx context.Context, sessionID int64) ([]domain.QueueItem, error) {
	return m.queue.ListBySession(ctx, sessionID)
}

func (m *ManageQueue) Reorder(ctx context.Context, sessionID int64, orderedIDs []int64) error {
	if err := m.queue.Reorder(ctx, sessionID, orderedIDs); err != nil {
		return err
	}
	m.notifier.QueueChanged(sessionID)
	return nil
}

func (m *ManageQueue) Remove(ctx context.Context, id int64) error {
	return m.mutate(ctx, id, func() error { return m.queue.Remove(ctx, id) })
}

func (m *ManageQueue) SetStatus(ctx context.Context, id int64, status domain.QueueStatus) error {
	return m.mutate(ctx, id, func() error { return m.queue.SetStatus(ctx, id, status) })
}

func (m *ManageQueue) SetScore(ctx context.Context, id int64, score int) error {
	return m.mutate(ctx, id, func() error { return m.queue.SetScore(ctx, id, score) })
}

func (m *ManageQueue) mutate(ctx context.Context, id int64, apply func() error) error {
	item, err := m.queue.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := apply(); err != nil {
		return err
	}
	m.notifier.QueueChanged(item.SessionID)
	return nil
}
