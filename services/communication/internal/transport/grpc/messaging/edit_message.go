package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) EditMessage(ctx context.Context, req *pb.EditMessageRequest) (*pb.EditMessageResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.EditMessage principal: %w", err)
	}

	input, err := converter.ToEditMessageInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.EditMessage request: %w", err)
	}

	value, version, err := h.service.EditMessage(
		ctx,
		actor,
		input.ConversationID,
		input.MessageID,
		input.ExpectedConversation,
		input.ExpectedMessage,
		input.Content,
	)
	if err != nil {
		return nil, fmt.Errorf("messaging.EditMessage: %w", err)
	}

	response, err := converter.FromEditMessageOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("messaging.EditMessage response: %w", err)
	}

	return response, nil
}
