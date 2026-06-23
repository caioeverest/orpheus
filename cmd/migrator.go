package cmd

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"

	"github.com/caioeverest/orpheus/internal/serverconfig"
	"github.com/caioeverest/orpheus/internal/serverdb"
	"github.com/caioeverest/orpheus/migrations"
)

func init() {
	rootCmd.AddCommand(migratorCmd)
}

var migratorCmd = &cobra.Command{
	Use:   "migrator <command>",
	Short: "Run database migrations",
	Long: `Run migrations against the configured Postgres database.

  migrator up        apply all pending migrations
  migrator down      roll back the most recent migration
  migrator version   print the current migration version`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := serverconfig.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		if cfg.DatabaseURL == "" {
			return fmt.Errorf("connecting to database: %w", serverdb.ErrMissingDatabaseURL)
		}

		ctx := cmd.Context()
		pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			return fmt.Errorf("connecting to database: %w", err)
		}
		defer pool.Close()

		if err := pool.Ping(ctx); err != nil {
			return fmt.Errorf("pinging database: %w", err)
		}

		return runMigration(ctx, pool, args[0])
	},
}

func runMigration(ctx context.Context, pool *pgxpool.Pool, action string) error {
	switch action {
	case "up":
		applied, err := migrations.Up(ctx, pool)
		if err != nil {
			return err
		}
		if len(applied) == 0 {
			fmt.Println("migrator: already up to date")
			return nil
		}
		fmt.Printf("migrator: applied %d migration(s): %v\n", len(applied), applied)
		return nil
	case "down":
		version, err := migrations.Down(ctx, pool)
		if err != nil {
			return err
		}
		if version == 0 {
			fmt.Println("migrator: nothing to roll back")
			return nil
		}
		fmt.Printf("migrator: rolled back migration %d\n", version)
		return nil
	case "version", "status":
		version, err := migrations.Version(ctx, pool)
		if err != nil {
			return err
		}
		fmt.Printf("migrator: current version %d\n", version)
		return nil
	default:
		return fmt.Errorf("unknown migrator command %q", action)
	}
}
