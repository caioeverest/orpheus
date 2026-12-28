package usecase

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/caioeverest/orpheus/internal/domain"
)

type LeaderboardEntry struct {
	SingerName   string
	Songs        int
	TotalScore   int
	AverageScore float64
}

type GetLeaderboard struct {
	queue  domain.QueueRepository
	guests domain.GuestRepository
}

func NewGetLeaderboard(queue domain.QueueRepository, guests domain.GuestRepository) *GetLeaderboard {
	return &GetLeaderboard{queue: queue, guests: guests}
}

// For returns singers ranked by average score (desc). Only done items carrying
// a score are counted, and every singer of a shared song is credited the full
// score. Singers are keyed by guest identity so a rename never splits a row;
// host-added names with no guest behind them fall back to a text key.
func (g *GetLeaderboard) For(ctx context.Context, sessionID int64) ([]LeaderboardEntry, error) {
	items, err := g.queue.ListBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	guests, err := g.guests.ListBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(guests))
	for _, guest := range guests {
		names[guest.ID] = guest.Name
	}

	bySinger := make(map[string]*LeaderboardEntry)
	order := make([]string, 0)
	credit := func(key, name string, score int) {
		e, ok := bySinger[key]
		if !ok {
			e = &LeaderboardEntry{SingerName: name}
			bySinger[key] = e
			order = append(order, key)
		}
		e.Songs++
		e.TotalScore += score
	}
	creditGuest := func(id int64, score int) {
		if name, ok := names[id]; ok {
			credit("g:"+strconv.FormatInt(id, 10), name, score)
		}
	}

	for _, it := range items {
		if it.Status != domain.StatusDone || it.Score == nil {
			continue
		}
		score := *it.Score
		if it.GuestID != nil {
			creditGuest(*it.GuestID, score)
		} else {
			name := domain.PrimarySinger(it.SingerName)
			credit("n:"+strings.ToLower(name), name, score)
		}
		for _, id := range it.CompanionGuestIDs {
			creditGuest(id, score)
		}
	}

	entries := make([]LeaderboardEntry, 0, len(order))
	for _, key := range order {
		e := bySinger[key]
		if e.Songs > 0 {
			e.AverageScore = float64(e.TotalScore) / float64(e.Songs)
		}
		entries = append(entries, *e)
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].AverageScore != entries[j].AverageScore {
			return entries[i].AverageScore > entries[j].AverageScore
		}
		if entries[i].TotalScore != entries[j].TotalScore {
			return entries[i].TotalScore > entries[j].TotalScore
		}
		return entries[i].SingerName < entries[j].SingerName
	})
	return entries, nil
}
