package handlers

import (
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
	"github.com/caioeverest/orpheus/internal/usecase"
)

type createSessionRequest struct {
	Locale string `json:"locale"`
}

type createSessionResponse struct {
	SessionID    int64  `json:"sessionId"`
	SessionToken string `json:"sessionToken"`
	HostToken    string `json:"hostToken"`
	QRURL        string `json:"qrUrl"`
}

type sessionResponse struct {
	ID        int64      `json:"id"`
	StartedAt time.Time  `json:"startedAt"`
	EndedAt   *time.Time `json:"endedAt,omitempty"`
	Active    bool       `json:"active"`
}

func toSessionResponse(s domain.Session) sessionResponse {
	return sessionResponse{ID: s.ID, StartedAt: s.StartedAt, EndedAt: s.EndedAt, Active: s.Active()}
}

type summaryResponse struct {
	ID         int64      `json:"id"`
	StartedAt  time.Time  `json:"startedAt"`
	EndedAt    *time.Time `json:"endedAt,omitempty"`
	Active     bool       `json:"active"`
	SongCount  int        `json:"songCount"`
	DoneCount  int        `json:"doneCount"`
	GuestCount int        `json:"guestCount"`
}

type summaryPageResponse struct {
	Sessions   []summaryResponse `json:"sessions"`
	NextCursor string            `json:"nextCursor,omitempty"`
}

type joinGuestRequest struct {
	DeviceUUID string `json:"deviceUuid"`
	Name       string `json:"name"`
}

type guestResponse struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	DeviceUUID string `json:"deviceUuid"`
}

type pushSubscribeRequest struct {
	DeviceUUID string `json:"deviceUuid"`
	Endpoint   string `json:"endpoint"`
	Keys       struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

type addQueueRequest struct {
	VideoID    string `json:"videoId"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	ArtworkURL string `json:"artworkUrl"`
	SingerName string `json:"singerName"`
	DeviceUUID string `json:"deviceUuid"`
}

type renameRequest struct {
	SingerName string `json:"singerName"`
	DeviceUUID string `json:"deviceUuid"`
}

type reorderRequest struct {
	OrderedIDs []int64 `json:"orderedIds"`
}

type scoreRequest struct {
	Score int `json:"score"`
}

type queueItemResponse struct {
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

func toQueueItemResponse(it domain.QueueItem) queueItemResponse {
	return queueItemResponse{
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

type searchResultResponse struct {
	VideoID      string  `json:"videoId"`
	Title        string  `json:"title"`
	Channel      string  `json:"channel"`
	ThumbnailURL string  `json:"thumbnailUrl"`
	DurationSecs int     `json:"durationSecs"`
	IsKaraoke    bool    `json:"isKaraoke"`
	KaraokeScore float64 `json:"karaokeScore"`
	Artist       string  `json:"artist,omitempty"`
	Album        string  `json:"album,omitempty"`
	ArtworkURL   string  `json:"artworkUrl,omitempty"`
}

type searchResponse struct {
	Results []searchResultResponse `json:"results"`
}

func toSearchResponse(results []usecase.SearchResult) searchResponse {
	out := searchResponse{Results: make([]searchResultResponse, 0, len(results))}
	for _, r := range results {
		out.Results = append(out.Results, searchResultResponse{
			VideoID:      r.Candidate.VideoID,
			Title:        r.Candidate.Title,
			Channel:      r.Candidate.Channel,
			ThumbnailURL: r.Candidate.ThumbnailURL,
			DurationSecs: int(r.Candidate.Duration.Seconds()),
			IsKaraoke:    r.Candidate.IsKaraoke,
			KaraokeScore: r.Candidate.KaraokeScore,
			Artist:       r.Metadata.Artist,
			Album:        r.Metadata.Album,
			ArtworkURL:   r.Metadata.ArtworkURL,
		})
	}
	return out
}

type leaderboardEntryResponse struct {
	SingerName   string  `json:"singerName"`
	Songs        int     `json:"songs"`
	TotalScore   int     `json:"totalScore"`
	AverageScore float64 `json:"averageScore"`
}

type leaderboardResponse struct {
	Entries []leaderboardEntryResponse `json:"entries"`
}
