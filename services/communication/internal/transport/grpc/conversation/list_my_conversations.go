package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) ListMyConversations(ctx context.Context, req *pb.ListMyConversationsRequest) (*pb.ListMyConversationsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.ListMyConversations principal: %w", err)
	}

	input, err := converter.ToListMyConversationsInput(req, actor, h.defaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("conversation.ListMyConversations request: %w", err)
	}

	value, err := h.service.ListMyConversations(ctx, actor, input.IncludeArchived, input.Limit, input.Cursor)
	if err != nil {
		return nil, fmt.Errorf("conversation.ListMyConversations: %w", err)
	}

	response, err := converter.FromListMyConversationsOutput(value, actor, input.IncludeArchived)
	if err != nil {
		return nil, fmt.Errorf("conversation.ListMyConversations response: %w", err)
	}

	return response, nil
}
