package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) GetSendOperation(ctx context.Context, req *pb.GetSendOperationRequest) (*pb.GetSendOperationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetSendOperation principal: %w", err)
	}

	input, err := converter.ToGetSendOperationInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetSendOperation request: %w", err)
	}

	operation, value, _, err := h.service.GetSendOperation(ctx, actor, input.ConversationID, input.OperationID)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetSendOperation: %w", err)
	}

	response, err := converter.FromGetSendOperationOutput(operation, value)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetSendOperation response: %w", err)
	}

	return response, nil
}
