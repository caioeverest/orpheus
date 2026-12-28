// Package migrations holds the cloud Postgres schema as timestamped SQL files
// embedded via go:embed, plus a minimal keyset-tracked runner driven by the
// `migrator` subcommand (up / down / version).
package migrations

import (
	"context"
	"embed"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed *.sql
var fsys embed.FS

// Migration is a single versioned up/down pair.
type Migration struct {
	Version int64
	Name    string
	Up      string
	Down    string
}

// Load parses the embedded SQL files into ordered migrations. It fails if any
// version is missing its up or down half, so a half-written migration cannot
// ship silently.
func Load() ([]Migration, error) {
	entries, err := fsys.ReadDir(".")
	if err != nil {
		return nil, fmt.Errorf("reading migrations: %w", err)
	}

	byVersion := make(map[int64]*Migration)
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		version, label, direction, perr := parseName(name)
		if perr != nil {
			return nil, perr
		}
		body, rerr := fsys.ReadFile(name)
		if rerr != nil {
			return nil, fmt.Errorf("reading %s: %w", name, rerr)
		}
		m := byVersion[version]
		if m == nil {
			m = &Migration{Version: version, Name: label}
			byVersion[version] = m
		}
		switch direction {
		case "up":
			m.Up = string(body)
		case "down":
			m.Down = string(body)
		}
	}

	out := make([]Migration, 0, len(byVersion))
	for _, m := range byVersion {
		if strings.TrimSpace(m.Up) == "" {
			return nil, fmt.Errorf("migration %d (%s) missing up SQL", m.Version, m.Name)
		}
		if strings.TrimSpace(m.Down) == "" {
			return nil, fmt.Errorf("migration %d (%s) missing down SQL", m.Version, m.Name)
		}
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

func parseName(name string) (int64, string, string, error) {
	base := strings.TrimSuffix(name, ".sql")
	dot := strings.LastIndex(base, ".")
	if dot < 0 {
		return 0, "", "", fmt.Errorf("migration %q is missing a .up/.down suffix", name)
	}
	direction := base[dot+1:]
	if direction != "up" && direction != "down" {
		return 0, "", "", fmt.Errorf("migration %q has unknown direction %q", name, direction)
	}
	stem := base[:dot]
	under := strings.Index(stem, "_")
	if under <= 0 {
		return 0, "", "", fmt.Errorf("migration %q is missing a numeric version prefix", name)
	}
	version, err := strconv.ParseInt(stem[:under], 10, 64)
	if err != nil {
		return 0, "", "", fmt.Errorf("migration %q has an invalid version: %w", name, err)
	}
	return version, stem[under+1:], direction, nil
}

// Open reserves one PostgreSQL session for a migration command. The advisory
// lock spans all migration transactions and is released when the pool closes.
func Open(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	opts, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parsing migration database URL: %w", err)
	}
	opts.MinConns = 0
	opts.MaxConns = 1
	opts.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, lockErr := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext('orpheus.schema_migrations'))`)
		return lockErr
	}
	return pgxpool.NewWithConfig(ctx, opts)
}

// Up applies every migration not yet recorded, each in its own transaction.
func Up(ctx context.Context, pool *pgxpool.Pool) ([]int64, error) {
	migs, err := Load()
	if err != nil {
		return nil, err
	}
	if err = ensureTable(ctx, pool); err != nil {
		return nil, err
	}
	done, err := appliedVersions(ctx, pool)
	if err != nil {
		return nil, err
	}
	var applied []int64
	for _, m := range migs {
		if done[m.Version] {
			continue
		}
		if err = runInTx(ctx, pool, m.Up, func(tx pgx.Tx) error {
			_, ierr := tx.Exec(ctx,
				`INSERT INTO schema_migrations (version) VALUES ($1)`, m.Version)
			return ierr
		}); err != nil {
			return applied, fmt.Errorf("applying migration %d (%s): %w", m.Version, m.Name, err)
		}
		applied = append(applied, m.Version)
	}
	return applied, nil
}

// Down rolls back the most recently applied migration.
func Down(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	migs, err := Load()
	if err != nil {
		return 0, err
	}
	if err = ensureTable(ctx, pool); err != nil {
		return 0, err
	}
	current, err := Version(ctx, pool)
	if err != nil {
		return 0, err
	}
	if current == 0 {
		return 0, nil
	}
	var target *Migration
	for i := range migs {
		if migs[i].Version == current {
			target = &migs[i]
			break
		}
	}
	if target == nil {
		return 0, fmt.Errorf("no down SQL found for applied version %d", current)
	}
	if err = runInTx(ctx, pool, target.Down, func(tx pgx.Tx) error {
		_, derr := tx.Exec(ctx,
			`DELETE FROM schema_migrations WHERE version = $1`, current)
		return derr
	}); err != nil {
		return 0, fmt.Errorf("rolling back migration %d (%s): %w", current, target.Name, err)
	}
	return current, nil
}

// Version returns the highest applied migration version, or 0 when none.
func Version(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	if err := ensureTable(ctx, pool); err != nil {
		return 0, err
	}
	var version *int64
	if err := pool.QueryRow(ctx,
		`SELECT MAX(version) FROM schema_migrations`).Scan(&version); err != nil {
		return 0, fmt.Errorf("reading migration version: %w", err)
	}
	if version == nil {
		return 0, nil
	}
	return *version, nil
}

func ensureTable(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    bigint PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return fmt.Errorf("creating schema_migrations: %w", err)
	}
	return nil
}

func appliedVersions(ctx context.Context, pool *pgxpool.Pool) (map[int64]bool, error) {
	rows, err := pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("reading applied migrations: %w", err)
	}
	defer rows.Close()

	done := make(map[int64]bool)
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("scanning applied migration: %w", err)
		}
		done[v] = true
	}
	return done, rows.Err()
}

func runInTx(ctx context.Context, pool *pgxpool.Pool, ddl string, after func(pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, ddl); err != nil {
		return err
	}
	if err := after(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
