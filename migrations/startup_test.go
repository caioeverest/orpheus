package migrations

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestConcurrentMigrationStartup(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()
	resetSchema(ctx, t, pool)
	defer resetSchema(ctx, t, pool)
	all, err := Load()
	require.NoError(t, err)

	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			session, openErr := Open(ctx, dsn)
			if openErr != nil {
				t.Errorf("open: %v", openErr)
				return
			}
			defer session.Close()
			if _, runErr := Up(ctx, session); runErr != nil {
				t.Errorf("migrator up: %v", runErr)
			}
		})
	}
	group.Wait()
	current, err := Version(ctx, pool)
	require.NoError(t, err)
	require.Equal(t, all[len(all)-1].Version, current)
}
