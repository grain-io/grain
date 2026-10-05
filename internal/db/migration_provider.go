package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/pressly/goose/v3"
)

//go:embed clickhouse_migrations/*.sql
var embedClickhouseMigrations embed.FS

//go:embed postgres_migrations/*.sql
var embedPostgresMigrations embed.FS

// MigrationStatus represents the status of database migrations.
type MigrationStatus string

const (
	StatusUpToDate    MigrationStatus = "up_to_date"
	StatusNeedsUpdate MigrationStatus = "needs_update"
)

type MigrationProvider struct {
	clickhouseProvider *goose.Provider
	postgresProvider   *goose.Provider
}

func NewMigrationProvider(clickhouse *sql.DB, postgres *sql.DB) (*MigrationProvider, error) {
	fsys, err := fs.Sub(embedClickhouseMigrations, "clickhouse_migrations")
	if err != nil {
		return nil, err
	}

	cp, err := goose.NewProvider(goose.DialectClickHouse, clickhouse, fsys)
	if err != nil {
		return nil, fmt.Errorf("clickhouse: %w", err)
	}

	fsys, err = fs.Sub(embedPostgresMigrations, "postgres_migrations")
	if err != nil {
		return nil, err
	}

	pp, err := goose.NewProvider(goose.DialectPostgres, postgres, fsys)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}

	return &MigrationProvider{
		clickhouseProvider: cp,
		postgresProvider:   pp,
	}, nil
}

func (p *MigrationProvider) HasPending(ctx context.Context) (pending bool, err error) {
	if pending, err = p.clickhouseProvider.HasPending(ctx); err != nil {
		return
	}

	if !pending {
		if pending, err = p.postgresProvider.HasPending(ctx); err != nil {
			return
		}
	}

	return
}

func (p *MigrationProvider) Migrate(ctx context.Context) error {
	if p.clickhouseProvider != nil {
		if err := p.migrate(ctx, p.clickhouseProvider); err != nil {
			return fmt.Errorf("clickhouse: %w", err)
		}
	}

	if p.postgresProvider != nil {
		if err := p.migrate(ctx, p.postgresProvider); err != nil {
			return fmt.Errorf("postgres: %w", err)
		}
	}

	return nil
}

func (p *MigrationProvider) migrate(ctx context.Context, provider *goose.Provider) error {
	res, err := provider.Up(ctx)
	if err != nil {
		return err
	}
	if res != nil {
		slog.Info("migrations applied", "results", res)
	}

	return nil
}

func (p *MigrationProvider) Close() error {
	if err := p.clickhouseProvider.Close(); err != nil {
		return err
	}
	if err := p.postgresProvider.Close(); err != nil {
		return err
	}
	return nil
}
