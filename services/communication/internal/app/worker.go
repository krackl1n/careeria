package app

import (
	"context"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/cleanupretry"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/sendrecovery"
	"github.com/krackl1n/careeria/services/communication/internal/worker"
)

func (a *App) Worker(ctx context.Context) (runtime.Component, error) {
	cfg := a.dependencies.Config
	schedule, err := cleanupretry.New(cfg.CleanupRetry)
	if err != nil {
		return nil, err
	}
	cleanup, err := attachmentcleanup.NewService(a.CleanupJobs(), a.Transactions(), a.dependencies.Files, a.clock, a.ids, schedule, cfg.Cleanup)
	if err != nil {
		return nil, err
	}
	recovery, err := sendrecovery.NewService(a.SendOperations(), a.Transactions(), a.clock, cfg.SendRecovery)
	if err != nil {
		return nil, err
	}
	sender, err := a.SendWorkflow()
	if err != nil {
		return nil, err
	}
	pool, err := worker.New(recovery, sender, cleanup, cfg.Worker, a.dependencies.Logger)
	if err != nil {
		return nil, err
	}
	return runtime.NewContextComponent(ctx, pool)
}
