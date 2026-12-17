package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) CreateContextConversation(ctx context.Context, req *pb.CreateContextConversationRequest) (*pb.CreateContextConversationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateContextConversation principal: %w", err)
	}

	input, err := converter.ToCreateContextConversationInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateContextConversation request: %w", err)
	}

	value, err := h.service.CreateContextConversation(ctx, actor, input.OperationID, input.ContextID, input.Type, input.Participants)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateContextConversation: %w", err)
	}

	response, err := converter.FromCreateContextConversationOutput(value)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateContextConversation response: %w", err)
	}

	return response, nil
}
