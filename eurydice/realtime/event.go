package realtime

import "github.com/caioeverest/orpheus/internal/domain"

const (
	EventSnapshot     = "snapshot"
	EventQueueChanged = "queue.changed"
	EventNowPlaying   = "now.playing"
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
	ID                int64   `json:"id"`
	SessionID         int64   `json:"sessionId"`
	GuestID           *int64  `json:"guestId,omitempty"`
	CompanionGuestIDs []int64 `json:"companionGuestIds,omitempty"`
	Position          int     `json:"position"`
	VideoID           string  `json:"videoId"`
	Title             string  `json:"title"`
	Artist            string  `json:"artist"`
	ArtworkURL        string  `json:"artworkUrl"`
	SingerName        string  `json:"singerName"`
	Status            string  `json:"status"`
	Score             *int    `json:"score,omitempty"`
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

type sessionEndedPayload struct {
	SessionID int64 `json:"sessionId"`
}

func toItem(it domain.QueueItem) Item {
	return Item{
		ID:                it.ID,
		SessionID:         it.SessionID,
		GuestID:           it.GuestID,
		CompanionGuestIDs: it.CompanionGuestIDs,
		Position:          it.Position,
		VideoID:           it.VideoID,
		Title:             it.Title,
		Artist:            it.Artist,
		ArtworkURL:        it.ArtworkURL,
		SingerName:        it.SingerName,
		Status:            string(it.Status),
		Score:             it.Score,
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
