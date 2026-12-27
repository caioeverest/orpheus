package testutil

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

type Queue struct {
	seq  int64
	Rows map[int64]domain.QueueItem
}

func NewQueue() *Queue {
	return &Queue{Rows: map[int64]domain.QueueItem{}}
}

func (r *Queue) Add(_ context.Context, item domain.QueueItem) (domain.QueueItem, error) {
	r.seq++
	item.ID = r.seq
	item.Position = len(r.Rows)
	if item.Status == "" {
		item.Status = domain.StatusQueued
	}
	r.Rows[item.ID] = item
	return item, nil
}

func (r *Queue) Get(_ context.Context, id int64) (domain.QueueItem, error) {
	it, ok := r.Rows[id]
	if !ok {
		return domain.QueueItem{}, domain.ErrQueueItemNotFound
	}
	return it, nil
}

func (r *Queue) ListBySession(_ context.Context, sessionID int64) ([]domain.QueueItem, error) {
	out := make([]domain.QueueItem, 0)
	for _, it := range r.Rows {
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

func (r *Queue) Reorder(_ context.Context, sessionID int64, orderedIDs []int64) error {
	for pos, id := range orderedIDs {
		if it, ok := r.Rows[id]; ok && it.SessionID == sessionID {
			it.Position = pos
			r.Rows[id] = it
		}
	}
	return nil
}

func (r *Queue) Remove(_ context.Context, id int64) error {
	delete(r.Rows, id)
	return nil
}

func (r *Queue) UpdatePlayback(_ context.Context, sessionID, id int64, status domain.QueueStatus, score *int) error {
	it, ok := r.Rows[id]
	if !ok || it.SessionID != sessionID {
		return domain.ErrQueueItemNotFound
	}
	it.Status = status
	if score != nil {
		it.Score = score
	}
	if status == domain.StatusDone || status == domain.StatusSkipped {
		now := time.Now()
		it.SungAt = &now
	}
	r.Rows[id] = it
	return nil
}

func (r *Queue) UpdateSinger(_ context.Context, id int64, singer string) error {
	it, ok := r.Rows[id]
	if !ok {
		return domain.ErrQueueItemNotFound
	}
	it.SingerName = singer
	r.Rows[id] = it
	return nil
}

func (r *Queue) ResetForReplay(_ context.Context, sessionID int64) error {
	for id, it := range r.Rows {
		if it.SessionID == sessionID {
			it.Status = domain.StatusQueued
			it.Score = nil
			r.Rows[id] = it
		}
	}
	return nil
}

func (r *Queue) ClaimUnattributed(
	_ context.Context, sessionID, guestID int64, singerName string,
) (int64, error) {
	var claimed int64
	for id, it := range r.Rows {
		if it.SessionID != sessionID || it.GuestID != nil {
			continue
		}
		if !strings.EqualFold(it.SingerName, singerName) {
			continue
		}
		it.GuestID = &guestID
		r.Rows[id] = it
		claimed++
	}
	return claimed, nil
}
