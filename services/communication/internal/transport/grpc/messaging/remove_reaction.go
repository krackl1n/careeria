package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) RemoveReaction(ctx context.Context, req *pb.RemoveReactionRequest) (*pb.RemoveReactionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.RemoveReaction principal: %w", err)
	}

	input, err := converter.ToRemoveReactionInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.RemoveReaction request: %w", err)
	}

	changed, version, err := h.service.RemoveReaction(ctx, actor, input.ConversationID, input.MessageID, input.Code, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("messaging.RemoveReaction: %w", err)
	}

	response, err := converter.FromRemoveReactionOutput(changed, version)
	if err != nil {
		return nil, fmt.Errorf("messaging.RemoveReaction response: %w", err)
	}

	return response, nil
}
