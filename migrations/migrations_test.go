package migrations

import (
	"context"
	"os"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLoadOrdersAndPairsMigrations(t *testing.T) {
	t.Parallel()
	migs, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(migs) == 0 {
		t.Fatal("expected at least one migration")
	}

	versions := make([]int64, len(migs))
	for i, m := range migs {
		versions[i] = m.Version
		if m.Up == "" || m.Down == "" {
			t.Errorf("migration %d (%s) missing up or down", m.Version, m.Name)
		}
		if m.Name == "" {
			t.Errorf("migration %d has empty name", m.Version)
		}
	}
	if !sort.SliceIsSorted(migs, func(i, j int) bool { return migs[i].Version < migs[j].Version }) {
		t.Errorf("migrations not sorted ascending: %v", versions)
	}
}

func TestUpDownRoundTrip(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping live migration round-trip")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("connect Postgres: %v", err)
	}
	// Close runs last: t.Cleanup is LIFO, so the schema reset below still has
	// a live pool.
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Skipf("ping Postgres: %v", err)
	}

	// Start from a clean slate so the round-trip is deterministic.
	resetSchema(ctx, t, pool)
	t.Cleanup(func() { resetSchema(context.Background(), t, pool) })

	migs, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	top := migs[len(migs)-1].Version

	applied, err := Up(ctx, pool)
	if err != nil {
		t.Fatalf("up: %v", err)
	}
	if len(applied) != len(migs) {
		t.Fatalf("applied %d migrations, want %d", len(applied), len(migs))
	}
	if v, _ := Version(ctx, pool); v != top {
		t.Fatalf("version after up = %d, want %d", v, top)
	}

	// Re-running up is idempotent.
	again, err := Up(ctx, pool)
	if err != nil {
		t.Fatalf("up idempotent: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("second up applied %d migrations, want 0", len(again))
	}

	// Roll every migration back down.
	for range migs {
		if _, err := Down(ctx, pool); err != nil {
			t.Fatalf("down: %v", err)
		}
	}
	if v, _ := Version(ctx, pool); v != 0 {
		t.Fatalf("version after full down = %d, want 0", v)
	}

	// And up again — proves down left a clean schema.
	if _, err := Up(ctx, pool); err != nil {
		t.Fatalf("up after down: %v", err)
	}
}

func resetSchema(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	stmts := []string{
		`DROP TABLE IF EXISTS push_subscriptions`,
		`DROP TABLE IF EXISTS auth_tokens`,
		`DROP TABLE IF EXISTS queue_items`,
		`DROP TABLE IF EXISTS guests`,
		`DROP TABLE IF EXISTS settings`,
		`DROP TABLE IF EXISTS sessions`,
		`DROP TABLE IF EXISTS users`,
		`DROP TABLE IF EXISTS schema_migrations`,
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatalf("reset schema (%s): %v", s, err)
		}
	}
}
