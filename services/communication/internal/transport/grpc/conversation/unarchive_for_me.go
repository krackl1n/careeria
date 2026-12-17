package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) UnarchiveConversationForMe(ctx context.Context, req *pb.UnarchiveConversationForMeRequest) (*pb.UnarchiveConversationForMeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.UnarchiveConversationForMe principal: %w", err)
	}

	input, err := converter.ToUnarchiveConversationForMeInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.UnarchiveConversationForMe request: %w", err)
	}

	value, err := h.service.UnarchiveConversationForMe(ctx, actor, input.ConversationID, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("conversation.UnarchiveConversationForMe: %w", err)
	}

	response, err := converter.FromUnarchiveConversationForMeOutput(value, actor)
	if err != nil {
		return nil, fmt.Errorf("conversation.UnarchiveConversationForMe response: %w", err)
	}

	return response, nil
}
