package app

import (
	"github.com/krackl1n/careeria/services/communication/internal/integrations/creationretry"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/events"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/requesthash"
	conversationcase "github.com/krackl1n/careeria/services/communication/internal/usecase/conversation"
	messagingcase "github.com/krackl1n/careeria/services/communication/internal/usecase/messaging"
)

func (a *App) Conversation() (*conversationcase.Service, error) {
	if a.conversation != nil {
		return a.conversation, nil
	}
	s, err := conversationcase.NewService(
		a.Conversations(),
		a.CreationRequests(),
		a.View(),
		a.ReadReceipts(),
		a.Outbox(),
		a.Transactions(),
		a.dependencies.Authorizer,
		a.dependencies.Identities,
		a.dependencies.Contexts,
		a.clock,
		a.ids,
		events.Encoder{},
		requesthash.Hasher{},
		creationretry.Retry{MaxAttempts: a.dependencies.Config.CreationAttempts},
		a.dependencies.Config.Conversation,
	)
	if err != nil {
		return nil, err
	}
	a.conversation = s
	return s, nil
}
func (a *App) SendWorkflow() (*messagingcase.SendWorkflow, error) {
	if a.workflow != nil {
		return a.workflow, nil
	}
	s, err := messagingcase.NewSendWorkflow(
		a.Conversations(),
		a.Messages(),
		a.SendOperations(),
		a.View(),
		a.ReadReceipts(),
		a.Outbox(),
		a.Transactions(),
		a.dependencies.Authorizer,
		a.dependencies.Files,
		a.clock,
		a.ids,
		events.Encoder{},
		a.dependencies.Config.Messaging,
	)
	if err != nil {
		return nil, err
	}
	a.workflow = s
	return s, nil
}
func (a *App) Messaging() (*messagingcase.Service, error) {
	if a.messaging != nil {
		return a.messaging, nil
	}
	workflow, err := a.SendWorkflow()
	if err != nil {
		return nil, err
	}
	s, err := messagingcase.NewService(
		a.Conversations(),
		a.Messages(),
		a.SendOperations(),
		a.ReadReceipts(),
		a.Reactions(),
		a.View(),
		a.CleanupJobs(),
		a.Outbox(),
		a.Transactions(),
		a.dependencies.Authorizer,
		a.dependencies.Files,
		workflow,
		creationretry.Retry{MaxAttempts: a.dependencies.Config.CreationAttempts},
		a.clock,
		a.ids,
		events.Encoder{},
		requesthash.Hasher{},
		a.dependencies.Config.Messaging,
	)
	if err != nil {
		return nil, err
	}
	a.messaging = s
	return s, nil
}
