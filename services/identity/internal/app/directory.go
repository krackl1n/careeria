package app

import (
	"fmt"
	handler "github.com/krackl1n/careeria/services/identity/internal/transport/grpc/directory"
	usecase "github.com/krackl1n/careeria/services/identity/internal/usecase/directory"
)

func (a *App) DirectoryHandler() (*handler.Handler, error) {
	service, err := usecase.NewService(a.Identities())
	if err != nil {
		return nil, fmt.Errorf("create identity directory service: %w", err)
	}
	return handler.NewHandler(service, a.IdentityProfiles())
}
