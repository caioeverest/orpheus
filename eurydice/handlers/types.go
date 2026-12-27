package handlers

import (
	"time"

	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/domain"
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
	Owner      string     `json:"owner,omitempty"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type userResponse struct {
	ID                 int64     `json:"id"`
	Username           string    `json:"username"`
	Role               string    `json:"role"`
	MustChangePassword bool      `json:"mustChangePassword"`
	CreatedAt          time.Time `json:"createdAt"`
}

func toUserResponse(u domain.User) userResponse {
	return userResponse{
		ID:                 u.ID,
		Username:           u.Username,
		Role:               string(u.Role),
		MustChangePassword: u.MustChangePassword,
		CreatedAt:          u.CreatedAt,
	}
}

type loginResponse struct {
	Token string       `json:"token"`
	User  userResponse `json:"user"`
}

type meResponse struct {
	User userResponse `json:"user"`
}

type changePasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

type usersResponse struct {
	Users []userResponse `json:"users"`
}

type statsResponse struct {
	Users           int64                   `json:"users"`
	Admins          int64                   `json:"admins"`
	Sessions        int64                   `json:"sessions"`
	ActiveSessions  int64                   `json:"activeSessions"`
	Guests          int64                   `json:"guests"`
	Songs           int64                   `json:"songs"`
	SongsDone       int64                   `json:"songsDone"`
	SessionsLast7d  int64                   `json:"sessionsLast7d"`
	SongsDoneLast7d int64                   `json:"songsDoneLast7d"`
	AverageScore    float64                 `json:"averageScore"`
	ScoredSongs     int64                   `json:"scoredSongs"`
	Daily           []dailyActivityResponse `json:"daily"`
}

type dailyActivityResponse struct {
	Date     string `json:"date"`
	Sessions int64  `json:"sessions"`
	Songs    int64  `json:"songs"`
}

type createUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type roleRequest struct {
	Role string `json:"role"`
}

type tempPasswordResponse struct {
	Password string `json:"password"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"newPassword"`
}

type forceChangeRequest struct {
	Required bool `json:"required"`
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
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	DeviceUUID string    `json:"deviceUuid"`
	CreatedAt  time.Time `json:"createdAt"`
}

func toGuestResponse(g domain.Guest) guestResponse {
	return guestResponse{
		ID:         g.ID,
		Name:       g.Name,
		DeviceUUID: g.DeviceUUID,
		CreatedAt:  g.CreatedAt,
	}
}

type guestListResponse struct {
	Guests []guestResponse `json:"guests"`
}

type addQueueRequest struct {
	VideoID           string  `json:"videoId"`
	Title             string  `json:"title"`
	Artist            string  `json:"artist"`
	ArtworkURL        string  `json:"artworkUrl"`
	SingerName        string  `json:"singerName"`
	DeviceUUID        string  `json:"deviceUuid"`
	GuestID           *int64  `json:"guestId,omitempty"`
	CompanionGuestIDs []int64 `json:"companionGuestIds,omitempty"`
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

func toQueueItemResponse(it domain.QueueItem) queueItemResponse {
	return queueItemResponse{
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
