package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) CloseConversationToReadOnly(ctx context.Context, req *pb.CloseConversationToReadOnlyRequest) (*pb.CloseConversationToReadOnlyResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.CloseConversationToReadOnly principal: %w", err)
	}

	input, err := converter.ToCloseConversationToReadOnlyInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.CloseConversationToReadOnly request: %w", err)
	}

	value, err := h.service.CloseConversationToReadOnly(ctx, actor, input.ConversationID, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("conversation.CloseConversationToReadOnly: %w", err)
	}

	response, err := converter.FromCloseConversationToReadOnlyOutput(value)
	if err != nil {
		return nil, fmt.Errorf("conversation.CloseConversationToReadOnly response: %w", err)
	}

	return response, nil
}
