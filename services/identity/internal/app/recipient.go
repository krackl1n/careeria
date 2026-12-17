package app

import (
	"fmt"

	recipienthandler "github.com/krackl1n/careeria/services/identity/internal/transport/grpc/recipient"
	recipientcase "github.com/krackl1n/careeria/services/identity/internal/usecase/recipient"
)

func (a *App) RecipientHandler() (*recipienthandler.Handler, error) {
	if a.recipientHandler != nil {
		return a.recipientHandler, nil
	}
	service, err := recipientcase.NewService(a.Identities())
	if err != nil {
		return nil, fmt.Errorf("create identity recipient service: %w", err)
	}
	handler, err := recipienthandler.NewHandler(service)
	if err != nil {
		return nil, err
	}
	a.recipientHandler = handler
	return handler, nil
}
