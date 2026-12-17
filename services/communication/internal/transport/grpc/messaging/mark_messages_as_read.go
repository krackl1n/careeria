package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) MarkMessagesAsRead(ctx context.Context, req *pb.MarkMessagesAsReadRequest) (*pb.MarkMessagesAsReadResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.MarkMessagesAsRead principal: %w", err)
	}

	input, err := converter.ToMarkMessagesAsReadInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.MarkMessagesAsRead request: %w", err)
	}

	value, version, err := h.service.MarkMessagesAsRead(ctx, actor, input.ConversationID, input.MessageID, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("messaging.MarkMessagesAsRead: %w", err)
	}

	response, err := converter.FromMarkMessagesAsReadOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("messaging.MarkMessagesAsRead response: %w", err)
	}

	return response, nil
}
