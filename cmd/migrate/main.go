package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	DBUrl              string `envconfig:"DB_URL" required:"true"`
	ClickHouseHost     string `envconfig:"CLICKHOUSE_HOST" required:"true"`
	ClickHousePort     string `envconfig:"CLICKHOUSE_PORT" default:"9000"`
	ClickHouseDB       string `envconfig:"CLICKHOUSE_DB" required:"true"`
	ClickHouseUser     string `envconfig:"CLICKHOUSE_USER" default:"default"`
	ClickHousePassword string `envconfig:"CLICKHOUSE_PASSWORD"`
}

func main() {
	godotenv.Load()

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err := migratePostgres(cfg.DBUrl, logger); err != nil {
		logger.Error("postgres migration failed", "error", err)
		os.Exit(1)
	}

	if err := migrateClickHouse(cfg, logger); err != nil {
		logger.Error("clickhouse migration failed", "error", err)
		os.Exit(1)
	}

	logger.Info("all migrations applied successfully")
}

func migratePostgres(dbUrl string, logger *slog.Logger) error {
	m, err := migrate.New("file://migrations/postgres", dbUrl)
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	logger.Info("postgres migrations applied")
	return nil
}

func migrateClickHouse(cfg Config, logger *slog.Logger) error {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{cfg.ClickHouseHost + ":" + cfg.ClickHousePort},
		Auth: clickhouse.Auth{
			Database: cfg.ClickHouseDB,
			Username: cfg.ClickHouseUser,
			Password: cfg.ClickHousePassword,
		},
	})
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx := context.Background()
	if err := conn.Ping(ctx); err != nil {
		return err
	}

	if err := ensureMigrationsTable(ctx, conn); err != nil {
		return err
	}

	applied, err := appliedMigrations(ctx, conn)
	if err != nil {
		return err
	}

	const dir = "migrations/clickhouse"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read clickhouse migrations dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}

		name := entry.Name()
		if applied[name] {
			logger.Info("clickhouse migration already applied, skipping", "file", name)
			continue
		}

		sql, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if err := conn.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if err := recordMigration(ctx, conn, name); err != nil {
			return err
		}
		logger.Info("applied clickhouse migration", "file", name)
	}

	return nil
}

func ensureMigrationsTable(ctx context.Context, conn clickhouse.Conn) error {
	return conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version String,
			applied_at DateTime DEFAULT now()
		) ENGINE = MergeTree()
		ORDER BY version
	`)
}

func appliedMigrations(ctx context.Context, conn clickhouse.Conn) (map[string]bool, error) {
	rows, err := conn.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("query applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan migration version: %w", err)
		}
		applied[version] = true
	}
	return applied, nil
}

func recordMigration(ctx context.Context, conn clickhouse.Conn, version string) error {
	return conn.Exec(ctx,
		`INSERT INTO schema_migrations (version) VALUES (?)`, version,
	)
}
