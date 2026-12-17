package app

import (
	"context"
	"fmt"
	"time"

	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	transport "github.com/krackl1n/careeria/services/assessment/internal/transport/grpc"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/assessmenttemplate"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/sessionexecution"
	"github.com/krackl1n/careeria/services/assessment/internal/worker"
)

type requestTimeout time.Duration

func (t requestTimeout) Timeout(string) time.Duration { return time.Duration(t) }

func (a *App) Runtimes(ctx context.Context) ([]runtime.Component, error) {
	cfg := a.dependencies.Config
	logger := a.dependencies.Logger

	templates, err := assessmenttemplate.NewHandler(a.templates, cfg.DefaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("initialize template handler: %w", err)
	}
	sessions, err := sessionexecution.NewHandler(a.sessions, cfg.DefaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("initialize session handler: %w", err)
	}

	component, err := metrics.New(cfg.Metrics)
	if err != nil {
		return nil, fmt.Errorf("initialize assessment metrics: %w", err)
	}
	grpcMetrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: component.Namespace(), Subsystem: "grpc"}, component.Registry())
	if err != nil {
		return nil, fmt.Errorf("initialize gRPC metrics: %w", err)
	}
	server, err := transport.NewServer(cfg.GRPCServer, logger, grpcMetrics, templates, sessions,
		&interceptor.MethodTimeoutConfig{Provider: requestTimeout(cfg.RequestTimeout)})
	if err != nil {
		return nil, fmt.Errorf("initialize assessment gRPC server: %w", err)
	}

	components := []runtime.Component{server, worker.New(ctx, "session-expiry", cfg.Expiry, logger, a.expiry.RunBatch)}
	if component.Enabled() {
		components = append(components, component)
	}

	if a.dispatch != nil {
		var cursor *readmodel.TimeCursor
		reconcile := func(ctx context.Context, limit int) (int, error) {
			count, next, err := a.dispatch.ReconcileBatch(ctx, limit, cursor)
			cursor = next
			return count, err
		}
		components = append(components,
			worker.New(ctx, "runner-recovery", cfg.RunnerWorker, logger, a.dispatch.RecoverExpired),
			worker.New(ctx, "runner-dispatch", cfg.RunnerWorker, logger, a.dispatch.DispatchBatch),
			worker.New(ctx, "runner-reconcile", cfg.RunnerWorker, logger, reconcile),
		)
	}
	return components, nil
}
