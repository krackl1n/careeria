package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/krackl1n/careeria/closer"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/file/internal/config"
	"github.com/krackl1n/careeria/services/file/internal/integrations/clamav"
	"github.com/krackl1n/careeria/services/file/internal/integrations/minio"
	"github.com/krackl1n/careeria/tracing"
)

type Dependencies struct {
	Config   config.Config
	Logger   *slog.Logger
	Closer   *closer.Closer
	Postgres *postgres.Client
	Storage  *minio.Client
	Scanner  *clamav.Client
}

func NewDependencies(ctx context.Context, cfg config.Config) (result *Dependencies, err error) {
	if ctx == nil {
		return nil, fmt.Errorf("file context is required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate file config: %w", err)
	}
	d := &Dependencies{Config: cfg, Logger: logger.New(cfg.Logger, nil), Closer: closer.New()}
	defer func() {
		if err != nil {
			err = errors.Join(err, d.Close())
		}
	}()
	telemetry, err := tracing.New(ctx, cfg.Tracing)
	if err != nil {
		return nil, fmt.Errorf("initialize tracing: %w", err)
	}
	d.Closer.AddFunc(func() error { return telemetry.Close(context.Background()) })
	d.Postgres, err = postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("connect file postgres: %w", err)
	}
	d.Closer.Add(d.Postgres)
	d.Storage, err = minio.New(cfg.Storage)
	if err != nil {
		return nil, fmt.Errorf("create MinIO client: %w", err)
	}
	d.Closer.Add(d.Storage)
	if err := d.Storage.Initialize(ctx); err != nil {
		return nil, fmt.Errorf("initialize private versioned bucket: %w", err)
	}
	d.Scanner, err = clamav.New(cfg.Antivirus, d.Storage)
	if err != nil {
		return nil, fmt.Errorf("create antivirus client: %w", err)
	}
	if err := d.Scanner.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect ClamAV: %w", err)
	}
	logger.SetDefault(d.Logger)
	return d, nil
}

func (d *Dependencies) Close() error {
	if d == nil || d.Closer == nil {
		return nil
	}
	return d.Closer.Close()
}
