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
	// GuestID stamps the queuing guest, nil for host-added or desktop items.
	GuestID *int64
	// CompanionGuestIDs are the additional singers sharing the song.
	CompanionGuestIDs []int64
}

// Actor is the authenticated caller acting on the queue: the host may touch
// any item, a guest only its own pending items.
type Actor struct {
	IsHost  bool
	GuestID *int64
}

func (a Actor) owns(item domain.QueueItem) bool {
	return a.GuestID != nil && item.GuestID != nil && *a.GuestID == *item.GuestID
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
		SessionID:         sessionID,
		GuestID:           in.GuestID,
		CompanionGuestIDs: in.CompanionGuestIDs,
		VideoID:           in.VideoID,
		Title:             in.Title,
		Artist:            in.Artist,
		ArtworkURL:        in.ArtworkURL,
		SingerName:        in.SingerName,
		Status:            domain.StatusQueued,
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

// RemoveAs removes an item enforcing the actor's permission: host removes any,
// a guest only its own queued item.
func (m *ManageQueue) RemoveAs(ctx context.Context, sessionID, id int64, actor Actor) error {
	if _, err := m.authorize(ctx, sessionID, id, actor); err != nil {
		return err
	}
	return m.Remove(ctx, id)
}

// RenameSingerAs updates an item's singer name under the same permission rule.
func (m *ManageQueue) RenameSingerAs(
	ctx context.Context, sessionID, id int64, actor Actor, singer string,
) (domain.QueueItem, error) {
	item, err := m.authorize(ctx, sessionID, id, actor)
	if err != nil {
		return domain.QueueItem{}, err
	}
	item.SingerName = singer
	if err := m.queue.UpdateSinger(ctx, id, singer); err != nil {
		return domain.QueueItem{}, err
	}
	m.notifier.QueueChanged(sessionID)
	return item, nil
}

// RecordScore stores the desktop-computed score and marks the item done.
func (m *ManageQueue) RecordScore(ctx context.Context, sessionID, id int64, score int) error {
	item, err := m.queue.Get(ctx, id)
	if err != nil {
		return err
	}
	if item.SessionID != sessionID {
		return domain.ErrQueueItemNotFound
	}
	if err := m.queue.SetScore(ctx, id, score); err != nil {
		return err
	}
	if err := m.queue.SetStatus(ctx, id, domain.StatusDone); err != nil {
		return err
	}
	m.notifier.QueueChanged(sessionID)
	return nil
}

// FairShuffle reorders the queued items so the same singer does not take
// consecutive turns where avoidable, leaving non-queued items in place.
func (m *ManageQueue) FairShuffle(ctx context.Context, sessionID int64) error {
	items, err := m.queue.ListBySession(ctx, sessionID)
	if err != nil {
		return err
	}
	var fixed, queued []domain.QueueItem
	for _, it := range items {
		if it.Status == domain.StatusQueued {
			queued = append(queued, it)
		} else {
			fixed = append(fixed, it)
		}
	}
	ordered := make([]int64, 0, len(items))
	for _, it := range fixed {
		ordered = append(ordered, it.ID)
	}
	for _, it := range fairOrder(queued) {
		ordered = append(ordered, it.ID)
	}
	return m.Reorder(ctx, sessionID, ordered)
}

// authorize loads the item, confirms it belongs to the session, and enforces
// the host-any / guest-own-pending rule.
func (m *ManageQueue) authorize(
	ctx context.Context, sessionID, id int64, actor Actor,
) (domain.QueueItem, error) {
	item, err := m.queue.Get(ctx, id)
	if err != nil {
		return domain.QueueItem{}, err
	}
	if item.SessionID != sessionID {
		return domain.QueueItem{}, domain.ErrQueueItemNotFound
	}
	if actor.IsHost {
		return item, nil
	}
	if !actor.owns(item) {
		return domain.QueueItem{}, domain.ErrPermissionDenied
	}
	if item.Status != domain.StatusQueued {
		return domain.QueueItem{}, domain.ErrPermissionDenied
	}
	return item, nil
}

// fairOrder round-robins queued items across singers in first-seen order.
func fairOrder(items []domain.QueueItem) []domain.QueueItem {
	groups := make(map[string][]domain.QueueItem)
	order := make([]string, 0)
	for _, it := range items {
		if _, ok := groups[it.SingerName]; !ok {
			order = append(order, it.SingerName)
		}
		groups[it.SingerName] = append(groups[it.SingerName], it)
	}
	out := make([]domain.QueueItem, 0, len(items))
	for len(out) < len(items) {
		for _, name := range order {
			g := groups[name]
			if len(g) == 0 {
				continue
			}
			out = append(out, g[0])
			groups[name] = g[1:]
		}
	}
	return out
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
