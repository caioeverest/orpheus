package usecase

import (
	"context"
	"slices"

	"github.com/caioeverest/orpheus/internal/domain"
)

type AddInput struct {
	VideoID           string
	Title             string
	Artist            string
	ArtworkURL        string
	SingerName        string
	GuestID           *int64
	CompanionGuestIDs []int64
}

type Actor struct {
	IsHost bool
	Guest  *domain.Guest
}

func (a Actor) owns(item domain.QueueItem) bool {
	return a.Guest != nil && a.Guest.SessionID == item.SessionID && item.GuestID != nil && a.Guest.ID == *item.GuestID
}

type ManageQueue struct {
	queue    domain.QueueRepository
	guests   domain.GuestRepository
	notifier domain.Notifier
}

func NewManageQueue(queue domain.QueueRepository, guests domain.GuestRepository, notifier domain.Notifier) *ManageQueue {
	return &ManageQueue{queue: queue, guests: guests, notifier: notifier}
}

func (m *ManageQueue) Add(ctx context.Context, sessionID int64, actor Actor, in AddInput) (domain.QueueItem, error) {
	item := domain.QueueItem{
		SessionID:  sessionID,
		VideoID:    in.VideoID,
		Title:      in.Title,
		Artist:     in.Artist,
		ArtworkURL: in.ArtworkURL,
		SingerName: in.SingerName,
		GuestID:    in.GuestID,
		Status:     domain.StatusQueued,
	}

	switch {
	case !actor.IsHost:
		if actor.Guest == nil || actor.Guest.SessionID != sessionID {
			return domain.QueueItem{}, domain.ErrPermissionDenied
		}
		item.GuestID = &actor.Guest.ID
		if item.SingerName == "" {
			item.SingerName = actor.Guest.Name
		}
	case item.GuestID != nil:
		lead, err := m.guests.Get(ctx, sessionID, *item.GuestID)
		if err != nil {
			return domain.QueueItem{}, err
		}
		item.SingerName = lead.Name
	}

	names := make([]string, 0, domain.MaxSingers)
	if item.SingerName != "" {
		names = append(names, item.SingerName)
	}
	for _, id := range in.CompanionGuestIDs {
		if (item.GuestID != nil && *item.GuestID == id) || slices.Contains(item.CompanionGuestIDs, id) {
			continue
		}
		if len(item.CompanionGuestIDs) >= domain.MaxSingers-1 {
			return domain.QueueItem{}, domain.ErrValidation
		}
		guest, err := m.guests.Get(ctx, sessionID, id)
		if err != nil {
			return domain.QueueItem{}, err
		}
		item.CompanionGuestIDs = append(item.CompanionGuestIDs, id)
		names = append(names, guest.Name)
	}
	item.SingerName = domain.JoinSingers(names)

	added, err := m.queue.Add(ctx, item)
	if err != nil {
		return domain.QueueItem{}, err
	}
	m.notifier.QueueChanged(sessionID)
	return added, nil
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

func (m *ManageQueue) UpdatePlayback(
	ctx context.Context, sessionID, id int64, status domain.QueueStatus, score *int,
) error {
	if err := m.queue.UpdatePlayback(ctx, sessionID, id, status, score); err != nil {
		return err
	}
	m.notifier.QueueChanged(sessionID)
	return nil
}

func (m *ManageQueue) RemoveAs(ctx context.Context, sessionID, id int64, actor Actor) error {
	if _, err := m.authorize(ctx, sessionID, id, actor); err != nil {
		return err
	}
	if err := m.queue.Remove(ctx, id); err != nil {
		return err
	}
	m.notifier.QueueChanged(sessionID)
	return nil
}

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
	if !actor.IsHost && (!actor.owns(item) || item.Status != domain.StatusQueued) {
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
