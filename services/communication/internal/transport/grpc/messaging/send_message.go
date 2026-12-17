package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.SendMessage principal: %w", err)
	}

	input, err := converter.ToSendMessageInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.SendMessage request: %w", err)
	}

	operation, value, version, err := h.service.SendMessage(
		ctx,
		actor,
		input.ConversationID,
		input.OperationID,
		input.Expected,
		input.Content,
		input.FileIDs,
		input.ReplyID,
	)
	if err != nil {
		return nil, fmt.Errorf("messaging.SendMessage: %w", err)
	}

	response, err := converter.FromSendMessageOutput(operation, value, version)
	if err != nil {
		return nil, fmt.Errorf("messaging.SendMessage response: %w", err)
	}

	return response, nil
}
