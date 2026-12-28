package usecase

import (
	"context"

	"github.com/caioeverest/orpheus/internal/domain"
)

// GetSystemStats is the admin dashboard's aggregate view of the deployment.
type GetSystemStats struct {
	stats domain.StatsRepository
}

func NewGetSystemStats(stats domain.StatsRepository) *GetSystemStats {
	return &GetSystemStats{stats: stats}
}

func (g *GetSystemStats) For(ctx context.Context, actor domain.User) (domain.SystemStats, error) {
	if actor.Role != domain.RoleAdmin {
		return domain.SystemStats{}, domain.ErrForbidden
	}
	return g.stats.Stats(ctx)
}
