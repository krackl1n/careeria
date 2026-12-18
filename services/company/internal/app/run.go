package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/company/internal/config"
	"github.com/krackl1n/careeria/shutdown"
)

func (a *App) Runtimes(ctx context.Context) ([]runtime.Component, error) {
	server, err := a.GRPCServer()
	if err != nil {
		return nil, err
	}
	components := []runtime.Component{server}
	metrics, err := a.Metrics()
	if err != nil {
		return nil, err
	}

	if metrics.Enabled() {
		components = append(components, metrics)
	}

	if a.dependencies.Config.EventsEnabled {
		worker, err := a.OutboxComponent(ctx)
		if err != nil {
			return nil, err
		}
		components = append(components, worker)
	}
	if raw := a.dependencies.Config.InvitationExpiryActor; raw != "" {
		actor, err := uuid.Parse(raw)
		if err != nil || actor == uuid.Nil {
			return nil, fmt.Errorf("invalid invitation expiry actor")
		}
		expiry, err := a.InvitationExpiry()
		if err != nil {
			return nil, err
		}
		components = append(components, runtime.NewPeriodic(ctx, "invitation-expiration", 5*time.Second, a.dependencies.Logger, func(ctx context.Context) error {
			_, err := expiry.ExpireInvitations(ctx, actor, 50)
			return err
		}))
	}
	return components, nil
}

func Run(parent context.Context) (result error) {
	if parent == nil {
		return fmt.Errorf("company context is required")
	}
	ctx, cancel := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dependencies, err := NewDependencies(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, dependencies.Close()) }()
	application, err := New(dependencies)
	if err != nil {
		return err
	}
	components, err := application.Runtimes(ctx)
	if err != nil {
		return err
	}
	group, err := runtime.Start(components...)
	if err != nil {
		return fmt.Errorf("start company service: %w", err)
	}
	dependencies.Logger.Info("starting company service", "addr", cfg.GRPCServer.Addr)
	var serveErr error
	select {
	case <-ctx.Done():
	case result := <-group.Results():
		if result.Err != nil {
			serveErr = fmt.Errorf("company runtime %q failed: %w", result.Name, result.Err)
		} else {
			serveErr = fmt.Errorf("company runtime %q stopped unexpectedly", result.Name)
		}
	}
	stoppers := make([]shutdown.Component, len(components))
	for i, component := range components {
		stoppers[i] = component
	}

	return errors.Join(serveErr, shutdown.Run(context.Background(), cfg.Shutdown, stoppers...))
}
