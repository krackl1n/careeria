package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) GetConversation(ctx context.Context, req *pb.GetConversationRequest) (*pb.GetConversationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.GetConversation principal: %w", err)
	}

	input, err := converter.ToGetConversationInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.GetConversation request: %w", err)
	}

	value, receipt, err := h.service.GetConversation(ctx, actor, input.ConversationID)
	if err != nil {
		return nil, fmt.Errorf("conversation.GetConversation: %w", err)
	}

	response, err := converter.FromGetConversationOutput(value, receipt, actor)
	if err != nil {
		return nil, fmt.Errorf("conversation.GetConversation response: %w", err)
	}

	if h.Topics != nil && response.Conversation.GetType() == pb.ConversationType_CONVERSATION_TYPE_DIRECT {
		response.DirectTopic, err = h.Topics.Topic(ctx, value.ID)
		if err != nil {
			return nil, fmt.Errorf("conversation.Topic: %w", err)
		}
	}
	// Enrich direct chats only after the service has verified participation.
	if h.Names != nil && response.Conversation.GetType() == pb.ConversationType_CONVERSATION_TYPE_DIRECT {
		var ids []string
		for _, p := range response.Participants {
			ids = append(ids, p.IdentityId)
		}
		if names, err := h.Names.DisplayNames(ctx, ids); err == nil {
			for _, p := range response.Participants {
				p.DisplayName = names[p.IdentityId]
			}
		}
	}
	return response, nil
}
