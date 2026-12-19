package app

import (
	handler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/conversation"
)

func (a *App) ConversationHandler() (*handler.Handler, error) {
	if a.conversationHandler != nil {
		return a.conversationHandler, nil
	}
	service, err := a.Conversation()
	if err != nil {
		return nil, err
	}
	h, err := handler.NewHandler(service, a.dependencies.Config.DefaultPageSize)
	if err != nil {
		return nil, err
	}
	h.Topics = a.Conversations()
	h.Names = a.dependencies.Identities
	a.conversationHandler = h
	return h, nil
}
