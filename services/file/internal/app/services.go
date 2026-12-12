package app

import (
	"github.com/krackl1n/careeria/services/file/internal/integrations/backoff"
	"github.com/krackl1n/careeria/services/file/internal/integrations/requesthash"
	bindingcase "github.com/krackl1n/careeria/services/file/internal/usecase/filebinding"
	checkcase "github.com/krackl1n/careeria/services/file/internal/usecase/filecheck"
	cleanupcase "github.com/krackl1n/careeria/services/file/internal/usecase/filecleanup"
	uploadcase "github.com/krackl1n/careeria/services/file/internal/usecase/fileupload"
)

func (a *App) Upload() (*uploadcase.Service, error) {
	if a.upload != nil {
		return a.upload, nil
	}
	s, err := uploadcase.NewService(
		a.files,
		a.sessions,
		a.bindings,
		a.jobs,
		a.transactions,
		a.authorizer,
		a.dependencies.Config.Purposes,
		a.dependencies.Storage,
		requesthash.Hasher{},
		a.clock,
		a.ids,
		a.dependencies.Config.Upload,
		a.dependencies.Config.Retention,
	)
	if err != nil {
		return nil, err
	}
	a.upload = s
	return s, nil
}

func (a *App) Binding() (*bindingcase.Service, error) {
	if a.binding != nil {
		return a.binding, nil
	}
	s, err := bindingcase.NewService(
		a.files,
		a.bindings,
		a.sessions,
		a.jobs,
		a.transactions,
		a.authorizer,
		a.dependencies.Storage,
		a.clock,
		a.ids,
		a.dependencies.Config.Binding,
		a.dependencies.Config.Retention,
	)
	if err != nil {
		return nil, err
	}
	a.binding = s
	return s, nil
}

func (a *App) Check() (*checkcase.Service, error) {
	if a.check != nil {
		return a.check, nil
	}
	s, err := checkcase.NewService(
		a.files,
		a.sessions,
		a.bindings,
		a.checks,
		a.transactions,
		a.dependencies.Config.Purposes,
		a.dependencies.Storage,
		a.dependencies.Scanner,
		a.clock,
		a.ids,
		a.dependencies.Config.Check,
	)
	if err != nil {
		return nil, err
	}
	a.check = s
	return s, nil
}

func (a *App) Cleanup() (*cleanupcase.Service, error) {
	if a.cleanup != nil {
		return a.cleanup, nil
	}
	cfg := a.dependencies.Config
	s, err := cleanupcase.NewService(
		a.files,
		a.sessions,
		a.bindings,
		a.jobs,
		a.transactions,
		a.dependencies.Storage,
		backoff.New(cfg.RetryBase, cfg.RetryMax),
		a.clock,
		a.ids,
		cfg.Cleanup,
		cfg.Retention,
	)
	if err != nil {
		return nil, err
	}
	a.cleanup = s
	return s, nil
}
