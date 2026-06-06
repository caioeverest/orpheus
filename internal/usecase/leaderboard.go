package usecase

import (
	"context"
	"sort"

	"github.com/caioeverest/orpheus/internal/domain"
)

type LeaderboardEntry struct {
	SingerName   string
	Songs        int
	TotalScore   int
	AverageScore float64
}

type GetLeaderboard struct {
	queue domain.QueueRepository
}

func NewGetLeaderboard(queue domain.QueueRepository) *GetLeaderboard {
	return &GetLeaderboard{queue: queue}
}

// For returns singers ranked by average score (desc). Only done items carrying
// a score are counted.
func (g *GetLeaderboard) For(ctx context.Context, sessionID int64) ([]LeaderboardEntry, error) {
	items, err := g.queue.ListBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	bySinger := make(map[string]*LeaderboardEntry)
	order := make([]string, 0)
	for _, it := range items {
		if it.Status != domain.StatusDone || it.Score == nil {
			continue
		}
		e, ok := bySinger[it.SingerName]
		if !ok {
			e = &LeaderboardEntry{SingerName: it.SingerName}
			bySinger[it.SingerName] = e
			order = append(order, it.SingerName)
		}
		e.Songs++
		e.TotalScore += *it.Score
	}

	entries := make([]LeaderboardEntry, 0, len(order))
	for _, name := range order {
		e := bySinger[name]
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
