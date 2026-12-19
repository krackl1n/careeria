package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) CreateDirectConversation(ctx context.Context, req *pb.CreateDirectConversationRequest) (*pb.CreateDirectConversationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateDirectConversation principal: %w", err)
	}

	input, err := converter.ToCreateDirectConversationInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateDirectConversation request: %w", err)
	}

	value, err := h.service.CreateDirectConversation(ctx, actor, input.OperationID, input.PeerID)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateDirectConversation: %w", err)
	}

	response, err := converter.FromCreateDirectConversationOutput(value)
	if err != nil {
		return nil, fmt.Errorf("conversation.CreateDirectConversation response: %w", err)
	}

	if h.Topics != nil && req.DirectTopic != "" {
		if err := h.Topics.SaveTopic(ctx, value.ID, req.DirectTopic); err != nil {
			return nil, fmt.Errorf("conversation.SaveTopic: %w", err)
		}
	}
	return response, nil
}
