package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) DeleteMessage(ctx context.Context, req *pb.DeleteMessageRequest) (*pb.DeleteMessageResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.DeleteMessage principal: %w", err)
	}

	input, err := converter.ToDeleteMessageInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.DeleteMessage request: %w", err)
	}

	value, version, err := h.service.DeleteMessage(ctx, actor, input.ConversationID, input.MessageID, input.ExpectedConversation, input.ExpectedMessage)
	if err != nil {
		return nil, fmt.Errorf("messaging.DeleteMessage: %w", err)
	}

	response, err := converter.FromDeleteMessageOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("messaging.DeleteMessage response: %w", err)
	}

	return response, nil
}
