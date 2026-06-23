// Package realtime is the session-scoped pub/sub hub that backs the SSE stream.
// It implements domain.Notifier so the usecases publish changes through it, and
// it fans those changes out to subscribed SSE connections without ever blocking
// on a slow consumer.
package realtime

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/domain"
)

const (
	// subscriberBuffer bounds a connection's backlog; a consumer that falls
	// behind drops events (and resyncs from the next full queue.changed) rather
	// than stalling the hub.
	subscriberBuffer = 16
	buildTimeout     = 5 * time.Second
)

var _ domain.Notifier = (*Hub)(nil)

type Hub struct {
	queue    domain.QueueRepository
	guests   domain.GuestRepository
	sessions domain.SessionRepository
	pusher   domain.UpNextPusher
	log      *zap.Logger

	mu          sync.Mutex
	topics      map[int64]map[*Subscription]struct{}
	lastPlaying map[int64]int64
}

func NewHub(
	queue domain.QueueRepository,
	guests domain.GuestRepository,
	sessions domain.SessionRepository,
	pusher domain.UpNextPusher,
	log *zap.Logger,
) *Hub {
	return &Hub{
		queue:       queue,
		guests:      guests,
		sessions:    sessions,
		pusher:      pusher,
		log:         log,
		topics:      map[int64]map[*Subscription]struct{}{},
		lastPlaying: map[int64]int64{},
	}
}

// Subscription is one SSE connection's view of a session topic. Close it once
// (the SSE handler defers it) to unsubscribe and release the channel.
type Subscription struct {
	hub       *Hub
	sessionID int64
	ch        chan Event
}

func (s *Subscription) Events() <-chan Event { return s.ch }

func (s *Subscription) Close() { s.hub.unsubscribe(s) }

func (h *Hub) Subscribe(sessionID int64) *Subscription {
	sub := &Subscription{hub: h, sessionID: sessionID, ch: make(chan Event, subscriberBuffer)}
	h.mu.Lock()
	defer h.mu.Unlock()
	subs := h.topics[sessionID]
	if subs == nil {
		subs = map[*Subscription]struct{}{}
		h.topics[sessionID] = subs
	}
	subs[sub] = struct{}{}
	return sub
}

func (h *Hub) unsubscribe(sub *Subscription) {
	h.mu.Lock()
	defer h.mu.Unlock()
	subs := h.topics[sub.sessionID]
	if subs == nil {
		return
	}
	if _, ok := subs[sub]; !ok {
		return
	}
	delete(subs, sub)
	close(sub.ch)
	if len(subs) == 0 {
		delete(h.topics, sub.sessionID)
	}
}

// publish fans an event out to a session's subscribers. The send is
// non-blocking under the lock: closing happens under the same lock so a send on
// a closed channel is impossible, and a full buffer drops the event.
func (h *Hub) publish(sessionID int64, ev Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for sub := range h.topics[sessionID] {
		select {
		case sub.ch <- ev:
		default:
			h.log.Warn("dropping event for slow subscriber",
				zap.Int64("session_id", sessionID), zap.String("event", ev.Name))
		}
	}
}

// Snapshot builds the initial event a connection receives: the full queue plus
// the currently playing item.
func (h *Hub) Snapshot(ctx context.Context, sessionID int64) (Event, error) {
	items, err := h.queue.ListBySession(ctx, sessionID)
	if err != nil {
		return Event{}, err
	}
	var np *Item
	if playing := findPlaying(items); playing != nil {
		it := toItem(*playing)
		np = &it
	}
	return Event{
		Name: EventSnapshot,
		Data: snapshotPayload{Items: toItems(items), NowPlaying: np},
	}, nil
}

func (h *Hub) QueueChanged(sessionID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()

	items, err := h.queue.ListBySession(ctx, sessionID)
	if err != nil {
		h.log.Error("building queue.changed", zap.Int64("session_id", sessionID), zap.Error(err))
		return
	}
	h.publish(sessionID, Event{Name: EventQueueChanged, Data: queueChangedPayload{Items: toItems(items)}})
	h.emitPlayingTransition(ctx, sessionID, items)
}

func (h *Hub) SessionChanged(sessionID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()

	sess, err := h.sessions.Get(ctx, sessionID)
	if err != nil {
		h.log.Error("building session event", zap.Int64("session_id", sessionID), zap.Error(err))
		return
	}
	if sess.Active() {
		return
	}
	h.publish(sessionID, Event{Name: EventSessionEnded, Data: sessionEndedPayload{SessionID: sessionID}})
	h.mu.Lock()
	delete(h.lastPlaying, sessionID)
	h.mu.Unlock()
}

// emitPlayingTransition emits now.playing and guest.up-next only when the
// playing item changes, so the up-next signal fires once per turn (the cue
// Phase 7 push relies on).
func (h *Hub) emitPlayingTransition(ctx context.Context, sessionID int64, items []domain.QueueItem) {
	playing := findPlaying(items)
	var playingID int64
	if playing != nil {
		playingID = playing.ID
	}

	h.mu.Lock()
	changed := h.lastPlaying[sessionID] != playingID
	if playingID == 0 {
		delete(h.lastPlaying, sessionID)
	} else {
		h.lastPlaying[sessionID] = playingID
	}
	h.mu.Unlock()

	if playing == nil || !changed {
		return
	}

	h.publish(sessionID, Event{Name: EventNowPlaying, Data: nowPlayingPayload{Item: toItem(*playing)}})

	up := nextQueued(items)
	if up == nil {
		return
	}
	payload := upNextPayload{
		ItemID:     up.ID,
		Title:      up.Title,
		SingerName: up.SingerName,
		GuestID:    up.GuestID,
	}
	if up.GuestID != nil {
		if guest, err := h.guests.Get(ctx, *up.GuestID); err == nil {
			payload.DeviceUUID = guest.DeviceUUID
		}
	}
	h.publish(sessionID, Event{Name: EventUpNext, Data: payload})

	// Web Push fires once per transition (this branch only runs when the
	// playing item changed). The pusher sends asynchronously, so it never
	// blocks the hub fan-out.
	if up.GuestID != nil && h.pusher != nil {
		h.pusher.PushUpNext(*up.GuestID, up.Title, up.SingerName)
	}
}
