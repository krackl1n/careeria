package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) ListThreadMessages(ctx context.Context, req *pb.ListThreadMessagesRequest) (*pb.ListThreadMessagesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListThreadMessages principal: %w", err)
	}

	input, err := converter.ToListThreadMessagesInput(req, h.defaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListThreadMessages request: %w", err)
	}

	value, err := h.service.ListThreadMessages(ctx, actor, input.ConversationID, input.RootID, input.After, input.Limit)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListThreadMessages: %w", err)
	}

	response, err := converter.FromListThreadMessagesOutput(value)
	if err != nil {
		return nil, fmt.Errorf("messaging.ListThreadMessages response: %w", err)
	}

	return response, nil
}
