package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) ListMessages(ctx context.Context, req *pb.ListMessagesRequest) (*pb.ListMessagesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListMessages principal: %w", err)
	}

	input, err := converter.ToListMessagesInput(req, h.defaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListMessages request: %w", err)
	}

	value, err := h.service.ListMessages(ctx, actor, input.ConversationID, input.Before, input.After, input.Limit)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListMessages: %w", err)
	}

	response, err := converter.FromListMessagesOutput(value)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListMessages response: %w", err)
	}

	return response, nil
}
