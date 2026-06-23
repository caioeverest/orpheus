package realtime

import "github.com/caioeverest/orpheus/internal/domain"

const (
	EventSnapshot     = "snapshot"
	EventQueueChanged = "queue.changed"
	EventNowPlaying   = "now.playing"
	EventUpNext       = "guest.up-next"
	EventSessionEnded = "session.ended"
)

// Event is one server-sent message: a named SSE event with a JSON payload.
type Event struct {
	Name string
	Data any
}

// Item is the JSON shape of a queue item streamed over SSE; it mirrors the REST
// queue item response so clients share one model.
type Item struct {
	ID         int64  `json:"id"`
	SessionID  int64  `json:"sessionId"`
	GuestID    *int64 `json:"guestId,omitempty"`
	Position   int    `json:"position"`
	VideoID    string `json:"videoId"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	ArtworkURL string `json:"artworkUrl"`
	SingerName string `json:"singerName"`
	Status     string `json:"status"`
	Score      *int   `json:"score,omitempty"`
}

type snapshotPayload struct {
	Items      []Item `json:"items"`
	NowPlaying *Item  `json:"nowPlaying"`
}

type queueChangedPayload struct {
	Items []Item `json:"items"`
}

type nowPlayingPayload struct {
	Item Item `json:"item"`
}

// upNextPayload carries enough identity for Phase 7 push: the guest target and
// the item that is about to play.
type upNextPayload struct {
	ItemID     int64  `json:"itemId"`
	Title      string `json:"title"`
	SingerName string `json:"singerName"`
	GuestID    *int64 `json:"guestId,omitempty"`
	DeviceUUID string `json:"deviceUuid,omitempty"`
}

type sessionEndedPayload struct {
	SessionID int64 `json:"sessionId"`
}

func toItem(it domain.QueueItem) Item {
	return Item{
		ID:         it.ID,
		SessionID:  it.SessionID,
		GuestID:    it.GuestID,
		Position:   it.Position,
		VideoID:    it.VideoID,
		Title:      it.Title,
		Artist:     it.Artist,
		ArtworkURL: it.ArtworkURL,
		SingerName: it.SingerName,
		Status:     string(it.Status),
		Score:      it.Score,
	}
}

func toItems(items []domain.QueueItem) []Item {
	out := make([]Item, 0, len(items))
	for _, it := range items {
		out = append(out, toItem(it))
	}
	return out
}

func findPlaying(items []domain.QueueItem) *domain.QueueItem {
	for i := range items {
		if items[i].Status == domain.StatusPlaying {
			return &items[i]
		}
	}
	return nil
}

func nextQueued(items []domain.QueueItem) *domain.QueueItem {
	for i := range items {
		if items[i].Status == domain.StatusQueued {
			return &items[i]
		}
	}
	return nil
}
