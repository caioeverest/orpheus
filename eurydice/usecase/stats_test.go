package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/caioeverest/orpheus/internal/domain"
)

type memStatsRepo struct {
	stats domain.SystemStats
	calls int
}

func (r *memStatsRepo) Stats(context.Context) (domain.SystemStats, error) {
	r.calls++
	return r.stats, nil
}

func TestGetSystemStatsRequiresAdmin(t *testing.T) {
	repo := &memStatsRepo{stats: domain.SystemStats{Sessions: 4}}
	uc := NewGetSystemStats(repo)
	ctx := context.Background()

	if _, err := uc.For(ctx, domain.User{Role: domain.RoleUser}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("normal user = %v, want ErrForbidden", err)
	}
	if repo.calls != 0 {
		t.Fatalf("stats queried %d times for a non-admin, want 0", repo.calls)
	}

	got, err := uc.For(ctx, domain.User{Role: domain.RoleAdmin})
	if err != nil {
		t.Fatalf("admin: %v", err)
	}
	if got.Sessions != 4 || repo.calls != 1 {
		t.Fatalf("stats = %+v after %d calls", got, repo.calls)
	}
}
