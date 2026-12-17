package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) AddReaction(ctx context.Context, req *pb.AddReactionRequest) (*pb.AddReactionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.AddReaction principal: %w", err)
	}

	input, err := converter.ToAddReactionInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.AddReaction request: %w", err)
	}

	value, version, err := h.service.AddReaction(ctx, actor, input.ConversationID, input.MessageID, input.Code, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("messaging.AddReaction: %w", err)
	}

	response, err := converter.FromAddReactionOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("messaging.AddReaction response: %w", err)
	}

	return response, nil
}
