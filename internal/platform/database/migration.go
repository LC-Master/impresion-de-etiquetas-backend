package database

import (
	"context"
	"embed"
	"fmt"
	"log/slog"

	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func RunMigrations(ctx context.Context, db *bun.DB, cfg *config.SQLServerConfig) error {
	if !cfg.RunMigration {
		slog.Info("database migrations disabled")
		return nil
	}

	migrations := migrate.NewMigrations()
	if err := migrations.Discover(migrationsFS); err != nil {
		return fmt.Errorf("failed to discover migrations: %w", err)
	}

	migrator := migrate.NewMigrator(db, migrations)

	var exists int
	if err := db.NewRaw("SELECT CASE WHEN OBJECT_ID('bun_migrations', 'U') IS NOT NULL THEN 1 ELSE 0 END").Scan(ctx, &exists); err != nil {
		return fmt.Errorf("failed to check migrations table: %w", err)
	}
	if exists == 0 {
		if err := migrator.Init(ctx); err != nil {
			return fmt.Errorf("failed to initialize migrator: %w", err)
		}
	}

	group, err := migrator.Migrate(ctx)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	if group.IsZero() {
		slog.Info("no new database migrations to apply")
		return nil
	}

	slog.Info("database migrations applied", "group_id", group.ID)
	return nil
}
