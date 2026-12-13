package app

import (
	handler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/messaging"
)

func (a *App) MessagingHandler() (*handler.Handler, error) {
	if a.messagingHandler != nil {
		return a.messagingHandler, nil
	}
	service, err := a.Messaging()
	if err != nil {
		return nil, err
	}
	h, err := handler.NewHandler(service, a.dependencies.Config.DefaultPageSize)
	if err != nil {
		return nil, err
	}
	a.messagingHandler = h
	return h, nil
}
