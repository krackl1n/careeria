package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) GetMessage(ctx context.Context, req *pb.GetMessageRequest) (*pb.GetMessageResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetMessage principal: %w", err)
	}

	input, err := converter.ToGetMessageInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetMessage request: %w", err)
	}

	value, err := h.service.GetMessage(ctx, actor, input.ConversationID, input.MessageID)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetMessage: %w", err)
	}

	response, err := converter.FromGetMessageOutput(value)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetMessage response: %w", err)
	}

	return response, nil
}
